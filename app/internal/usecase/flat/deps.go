package flat

import (
	"context"

	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

//go:generate mockgen -source=deps.go -destination=mock/deps.go -package=mock
type repository interface {
	CreateFlat(ctx context.Context, flat entity.Flat) (*entity.Flat, error)
	UpdateFlat(ctx context.Context, flat entity.Flat) (*entity.Flat, error)
	GetSubscriberEmails(ctx context.Context, houseID int) ([]string, error)
	CreateNotification(ctx context.Context, email, message string) error
}
