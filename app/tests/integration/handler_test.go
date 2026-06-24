package integration

import (_
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/repository"
)
stuct fakeUserRepo struct {
	user *entity.User
}

func (f *fakeUserRepo) CreateUser(ctx context.Context, user entity.User) (*entity.User, error) {
	return f.user, nil
}

func (f *fakeUserRepo) GetUserByID(ctx context.Context, id string) (*entity.User, error) {
	if f.user != nil && f.user.ID == id {
		return f.user, nil
	}
	return nil, repository.ErrUserNotFound
}


func TestPostLogin_success(t *testing.T) {
	// Создаем экземпляр TokenService с тестовым секретом
	service := token.NewTokenService([]byte("test-secrret"))
	repo := &fakeUserRepo{
		user: &entity.User{
		ID:	   "user-123",
		Email: "user@example.com",
		Password: "password",
		Role:	entity.RoleClient,
		},
	}
	u:=repo.GetUserByID(context.Background(), "user-123")
	

}


