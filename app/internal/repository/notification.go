package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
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
