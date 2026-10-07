package repository

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

type NotificationRow struct {
	ID        int       `db:"id"`
	Email     string    `db:"email"`
	Message   string    `db:"message"`
	CreatedAt time.Time `db:"created_at"`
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
	if err = r.conn.SelectContext(ctx, &rows, sqlStr, args...); err != nil {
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
		if err = tx.SelectContext(ctx, &rows, selectSQL, args...); err != nil {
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
			Set("status", "processing").Set("updated_at", time.Now()).
			Where(sq.Eq{"id": ids}).
			ToSql()
		if err != nil {
			return fmt.Errorf("error building update query: %w", err)
		}
		if _, err = tx.ExecContext(ctx, updateSQL, updateArgs...); err != nil {
			return fmt.Errorf("error claiming notifications: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) MarkNotificationPending(ctx context.Context, id int) error {
	sqlStr, args, err := r.qb.
		Update("notification_outbox").
		Set("status", "pending").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building update: %w", err)
	}

	if _, err = r.conn.ExecContext(ctx, sqlStr, args...); err != nil {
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

	if _, err = r.conn.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("error marking notification: %w", err)
	}
	return nil
}

const lostNotificationThreshold = 10 * time.Minute

func (r *Repository) RemarkLostNotifications(ctx context.Context) ([]entity.Notification, error) {
	var result []entity.Notification

	err := r.WithTx(ctx, func(tx *sqlx.Tx) error {
		cutoff := time.Now().Add(-lostNotificationThreshold)

		selectSQL, args, err := r.qb.
			Select("id", "email", "message", "created_at").
			From("notification_outbox").
			Where(sq.Eq{"status": "processing"}).
			Where(sq.Lt{"updated_at": cutoff}).
			Suffix("FOR UPDATE SKIP LOCKED").
			ToSql()
		if err != nil {
			return fmt.Errorf("error building select query: %w", err)
		}

		var rows []NotificationRow
		if err = tx.SelectContext(ctx, &rows, selectSQL, args...); err != nil {
			return fmt.Errorf("error selecting lost notifications: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}

		ids := make([]int, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
			result = append(result, entity.Notification{
				ID:        row.ID,
				Email:     row.Email,
				Message:   row.Message,
				CreatedAt: row.CreatedAt,
			})
		}

		updateSQL, updateArgs, err := r.qb.
			Update("notification_outbox").
			Set("status", "pending").Set("updated_at", time.Now()).
			Where(sq.Eq{"id": ids}).
			ToSql()
		if err != nil {
			return fmt.Errorf("error building update query: %w", err)
		}
		if _, err = tx.ExecContext(ctx, updateSQL, updateArgs...); err != nil {
			return fmt.Errorf("error remarking lost notifications: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
