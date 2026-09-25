package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

type NotificationRow struct {
	ID      int    `db:"id"`
	Email   string `db:"email"`
	Message string `db:"message"`
}

func (r *Repository) GetPendingNotifications(ctx context.Context) ([]entity.Notification, error) {
	sqlStr, args, err := r.qb.
		Select("id", "email", "message").
		From("notification_outbox").
		Where(sq.Eq{"status": "pending"}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building query: %w", err)
	}

	var rows []NotificationRow
	if err := r.conn.SelectContext(ctx, &rows, sqlStr, args...); err != nil {
		return nil, fmt.Errorf("error getting pending notification: %w", err)
	}
	notifications := make([]entity.Notification, 0, len(rows))
	for _, row := range rows {
		notifications = append(notifications, entity.Notification{
			ID:      row.ID,
			Email:   row.Email,
			Message: row.Message,
		})
	}
	return notifications, nil
}

// ClaimPendingNotifications выбирает до limit уведомлений со статусом pending
// и сразу помечает их как processing - внутри одной транзакции с
// SELECT ... FOR UPDATE SKIP LOCKED. Это позволяет запускать несколько
// инстансов воркера одновременно: каждый инстанс блокирует на время
// транзакции только те строки, которые он читает, а SKIP LOCKED заставляет
// остальных инстансов пропускать уже занятые строки вместо того чтобы
// ждать снятия блокировки. Статус processing переживает коммит и остаётся
// видимым остальным инстансам уже после того, как блокировка снята.
func (r *Repository) ClaimPendingNotifications(ctx context.Context, limit int) ([]entity.Notification, error) {
	var result []entity.Notification

	err := r.WithTx(ctx, func(tx *sqlx.Tx) error {
		selectSQL, args, err := r.qb.
			Select("id", "email", "message").
			From("notification_outbox").
			Where(sq.Eq{"status": "pending"}).
			Suffix("FOR UPDATE SKIP LOCKED").
			Limit(uint64(limit)).
			ToSql()
		if err != nil {
			return fmt.Errorf("error building select query: %w", err)
		}

		var rows []NotificationRow
		if err := tx.SelectContext(ctx, &rows, selectSQL, args...); err != nil {
			return fmt.Errorf("error selecting pending notifications: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}

		ids := make([]int, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
			result = append(result, entity.Notification{
				ID:      row.ID,
				Email:   row.Email,
				Message: row.Message,
			})
		}

		updateSQL, updateArgs, err := r.qb.
			Update("notification_outbox").
			Set("status", "processing").
			Where(sq.Eq{"id": ids}).
			ToSql()
		if err != nil {
			return fmt.Errorf("error building update query: %w", err)
		}
		if _, err := tx.ExecContext(ctx, updateSQL, updateArgs...); err != nil {
			return fmt.Errorf("error claiming notifications: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// MarkNotificationPending возвращает уведомление обратно в статус pending -
// используется, когда отправка (Sender.SendEmail) не удалась, чтобы
// уведомление было повторно взято в обработку на следующем тике воркера.
func (r *Repository) MarkNotificationPending(ctx context.Context, id int) error {
	sqlStr, args, err := r.qb.
		Update("notification_outbox").
		Set("status", "pending").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building update: %w", err)
	}

	if _, err := r.conn.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("error marking notification pending: %w", err)
	}
	return nil
}

func (r *Repository) MarkNotificationSent(ctx context.Context, id int) error {
	sqlStr, args, err := r.qb.
		Update("notification_outbox").
		Set("status", "sent").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building update: %w", err)
	}

	if _, err := r.conn.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("error marking notification: %w", err)
	}
	return nil
}
