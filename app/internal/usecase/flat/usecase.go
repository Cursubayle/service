package flat

import (
	"context"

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
	res, err := u.repo.CreateFlat(ctx, flat)
	if err != nil {
		return nil, err
	}
	// res.HouseID
	// функция обращения к подписчикам по хаус айди
	// и запихивание их в аутбокс следующим действием

	return res, nil
}

func (u *Usecase) Update(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	return u.repo.UpdateFlat(ctx, flat)
}
