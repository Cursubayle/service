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

// claimBatchSize - сколько уведомлений забирает в работу один вызов
// SendPendingNotifications. Ограничение нужно, чтобы не вычитывать
// неограниченное число pending-строк за раз.
const claimBatchSize = 50

// SendPendingNotifications забирает из notification_outbox до claimBatchSize
// уведомлений со статусом pending (сразу помечая их processing, чтобы другие
// инстансы воркера их не забрали повторно) и пытается отправить каждое через
// Sender. Успешно отправленные помечаются как sent; неудачные возвращаются
// обратно в pending и будут повторно обработаны при следующем вызове.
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
				if pendingErr := u.repo.MarkNotificationPending(ctx, n.ID); pendingErr != nil {
					u.logger.Error(ctx, pendingErr)
				}
				return
			}
			if sentErr := u.repo.MarkNotificationSent(ctx, n.ID); sentErr != nil {
				u.logger.Error(ctx, sentErr)
			}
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
			// Ошибка уже залогирована внутри SendPendingNotifications, тут её
			// намеренно игнорируем, чтобы не логировать дважды.
			_ = u.SendPendingNotifications(ctx)
		}
	}
}
