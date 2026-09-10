package flat

import (
	"context"
	"fmt"

	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

type Usecase struct {
	repo repository
}

func NewUsecase(repo repository) *Usecase {
	return &Usecase{
		repo: repo,
	}
}

/*

Пишем квартиру в бд

Получаем имейлы юзеров-подсписчиков

Пишем их в бд

*/

func (u *Usecase) Handle(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	res, err := u.repo.CreateFlat(ctx, flat)
	if err != nil {
		return nil, err
	}
	subs, err := u.repo.GetSubscriberEmails(ctx, res.HouseID)
	if err != nil {
		return nil, fmt.Errorf("error getting subscribers emails: %w", err)
	}
	message := fmt.Sprintf("Появилась новая квартира (%d) в домe (%d)", res.ID, res.HouseID)
	for _, email := range subs {
		if err := u.repo.CreateNotification(ctx, email, message); err != nil {
			return nil, fmt.Errorf("error creating notification %w", err)
		}
	}
	return res, nil
}

func (u *Usecase) Update(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	return u.repo.UpdateFlat(ctx, flat)
}
