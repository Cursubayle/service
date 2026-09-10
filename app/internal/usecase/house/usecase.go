package house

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

func (u *Usecase) Handle(ctx context.Context, house entity.House) (*entity.House, error) {
	return u.repo.CreateHouse(ctx, house)
}

func (u *Usecase) GetFlats(ctx context.Context, houseID int, role entity.Role) ([]entity.Flat, error) {
	var status *entity.Status
	if !role.IsModerator() {
		approved := entity.StatusApproved
		status = &approved
	}
	return u.repo.GetFlatsByHouseID(ctx, houseID, status)
}

func (u *Usecase) Subscribe(ctx context.Context, houseID int, email string) error {
	return u.repo.CreateSubscription(ctx, houseID, email)
}
