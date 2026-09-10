package notifier

import (
	"context"
	"sync"
	"time"

	"github.com/timurzdev/mentorship-test-task/pkg/sender"
)

type Usecase struct {
	repo   repository
	sender *sender.Sender
}

func NewUsecase(repo repository, sender *sender.Sender) *Usecase {
	return &Usecase{
		repo:   repo,
		sender: sender,
	}
}

// SendPendingNotifications читает из notification_outbox все уведомления
// со статусом pending и пытается отправить каждое через Sender.
// Успешно отправленные помечаются как sent; неудачные остаются pending
// и будут повторно обработаны при следующем вызове.
func (u *Usecase) SendPendingNotifications(ctx context.Context) error {
	notifications, err := u.repo.GetPendingNotifications(ctx)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	for _, n := range notifications {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := u.sender.SendEmail(ctx, n.Email, n.Message); err != nil {
				return
			}
			u.repo.MarkNotificationSent(ctx, n.ID)

		}()

	}
	wg.Wait()
	return nil
}

func (u *Usecase) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			u.SendPendingNotifications(ctx)
		}
	}
}
