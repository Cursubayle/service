package notifier

import (
	"context"

	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

//go:generate mockgen -source=deps.go -destination=mock/deps.go -package=mock
type repository interface {
	ClaimPendingNotifications(ctx context.Context, limit int) ([]entity.Notification, error)
	MarkNotificationSent(ctx context.Context, id int) error
	MarkNotificationPending(ctx context.Context, id int) error
	RemarkLostNotifications(ctx context.Context) ([]entity.Notification, error)
}
