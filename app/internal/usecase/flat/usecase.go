package flat

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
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

func (u *Usecase) Handle(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	var res *entity.Flat
	err := u.repo.WithTx(ctx, func(tx *sqlx.Tx) error {
		var err error
		res, err = u.repo.CreateFlatTx(ctx, flat, tx)
		if err != nil {
			return err
		}

		subs, err := u.repo.GetSubscriberEmailsTx(ctx, tx, res.HouseID)
		if err != nil {
			return fmt.Errorf("error getting subscribers emails: %w", err)
		}

		message := fmt.Sprintf("Появилась новая квартира (%d) в домe (%d)", res.ID, res.HouseID)
		for _, email := range subs {
			if err := u.repo.CreateNotificationTx(ctx, tx, email, message); err != nil {
				return fmt.Errorf("error creating notification: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (u *Usecase) Update(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	return u.repo.UpdateFlat(ctx, flat)
}
