package flat

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

//go:generate mockgen -source=deps.go -destination=mock/deps.go -package=mock
type repository interface {
	UpdateFlat(ctx context.Context, flat entity.Flat) (*entity.Flat, error)
	CreateFlatTx(ctx context.Context, flat entity.Flat, tx *sqlx.Tx) (*entity.Flat, error)
	GetSubscriberEmailsTx(ctx context.Context, tx *sqlx.Tx, houseID int) ([]string, error)
	CreateNotificationTx(ctx context.Context, tx *sqlx.Tx, email, message string) error
	WithTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error
}
