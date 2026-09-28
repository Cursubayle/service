package notifier

import (
	"context"
	"sync"
	"time"

	"github.com/timurzdev/mentorship-test-task/internal/deps"
	"github.com/timurzdev/mentorship-test-task/pkg/sender"
)

type Usecase struct {
	repo   repository
	sender *sender.Sender
	logger deps.Logger
}

func NewUsecase(repo repository, sender *sender.Sender, logger deps.Logger) *Usecase {
	return &Usecase{
		repo:   repo,
		sender: sender,
		logger: logger,
	}
}

const claimBatchSize = 50

const remarkInterval = 5 * time.Minute

const statusUpdateTimeout = 5 * time.Second

func (u *Usecase) SendPendingNotifications(ctx context.Context) error {
	notifications, err := u.repo.ClaimPendingNotifications(ctx, claimBatchSize)
	if err != nil {
		u.logger.Error(ctx, err)
		return err
	}
	var wg sync.WaitGroup
	for _, n := range notifications {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if sendErr := u.sender.SendEmail(ctx, n.Email, n.Message); sendErr != nil {
				u.logger.Info(ctx, "failed to send notification, will retry", "notification_id", n.ID, "error", sendErr.Error())

				updateCtx, cancel := context.WithTimeout(context.Background(), statusUpdateTimeout)
				defer cancel()
				if pendingErr := u.repo.MarkNotificationPending(updateCtx, n.ID); pendingErr != nil {
					u.logger.Error(ctx, pendingErr)
				}
				return
			}

			updateCtx, cancel := context.WithTimeout(context.Background(), statusUpdateTimeout)
			defer cancel()
			if sentErr := u.repo.MarkNotificationSent(updateCtx, n.ID); sentErr != nil {
				u.logger.Error(ctx, sentErr)
			}
		}()
	}
	wg.Wait()
	return nil
}

func (u *Usecase) RemarkLostNotifications(ctx context.Context) error {
	recovered, err := u.repo.RemarkLostNotifications(ctx)
	if err != nil {
		u.logger.Error(ctx, err)
		return err
	}
	if len(recovered) > 0 {
		u.logger.Info(ctx, "recovered lost notifications", "count", len(recovered))
	}
	return nil
}

func (u *Usecase) Run(ctx context.Context) {
	sendTicker := time.NewTicker(5 * time.Second)
	defer sendTicker.Stop()

	remarkTicker := time.NewTicker(remarkInterval)
	defer remarkTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-sendTicker.C:
			_ = u.SendPendingNotifications(ctx)
		case <-remarkTicker.C:
			_ = u.RemarkLostNotifications(ctx)
		}
	}
}
