package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) GetSubscriberEmails(ctx context.Context, houseID int) ([]string, error) {
	sqlStr, args, err := r.qb.
		Select("email").
		From("subscriptions").
		Where(sq.Eq{"house_id": houseID}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building select query: %w", err)
	}

	var emails []string
	if err := r.conn.SelectContext(ctx, &emails, sqlStr, args...); err != nil {
		return nil, fmt.Errorf("error getting subscriber emails: %w", err)
	}
	return emails, nil
}

func (r *Repository) CreateNotification(ctx context.Context, email, message string) error {
	sqlStr, args, err := r.qb.
		Insert("notification_outbox").
		SetMap(map[string]any{"email": email, "message": message}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building insert query: %w", err)
	}

	if _, err := r.conn.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("error creating notification: %w", err)
	}
	return nil
}
