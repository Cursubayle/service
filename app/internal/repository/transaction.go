package repository

import (
	"context"
	"fmt"

	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
)

type txFunc func(tx *sqlx.Tx) error

func sqlxTransaction(ctx context.Context, db *sqlx.DB, f txFunc) (txErr error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			panicErr := fmt.Errorf("panic in txFunc: %v", r)
			if rbErr := tx.Rollback(); rbErr != nil {
				panicErr = errors.Join(panicErr, fmt.Errorf("rollback failed: %w", rbErr))
			}
			txErr = panicErr
			return
		}

		if txErr != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				txErr = errors.Join(txErr, fmt.Errorf("rollback failed: %w", rbErr))
			}
			return
		}

		if err := tx.Commit(); err != nil {
			txErr = fmt.Errorf("error committing transaction: %w", err)
		}
	}()

	if err := f(tx); err != nil {
		return fmt.Errorf("error during transaction: %w", err)
	}

	return nil
}

func (r *Repository) GetSubscriberEmailsTx(ctx context.Context, tx *sqlx.Tx, houseID int) ([]string, error) {
	sqlStr, args, err := r.qb.
		Select("email").
		From("subscriptions").
		Where(sq.Eq{"house_id": houseID}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building select query: %w", err)
	}

	var emails []string

	if err := tx.SelectContext(ctx, &emails, sqlStr, args...); err != nil {
		return nil, fmt.Errorf("error getting subscriber emails: %w", err)
	}
	return emails, nil
}

func (r *Repository) CreateNotificationTx(ctx context.Context, tx *sqlx.Tx, email, message string) error {
	sqlStr, args, err := r.qb.
		Insert("notification_outbox").
		SetMap(map[string]any{"email": email, "message": message}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building insert query: %w", err)
	}

	if _, err := tx.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("error creating notification: %w", err)
	}
	return nil
}
