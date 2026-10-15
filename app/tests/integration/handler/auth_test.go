//go:build integration

package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	authhandler "github.com/timurzdev/mentorship-test-task/internal/handler/auth"
	"github.com/timurzdev/mentorship-test-task/internal/service/helpers"
)

func Test_PostRegisterAndLogin(t *testing.T) {
	cleanupDatabase(t)
	authHandler := authhandler.NewHandler(testContainer.GetTokenService(), testContainer.GetLogger(), testRepo)

	resp, err := authHandler.PostRegister(testCtx, generated.PostRegisterRequestObject{
		Body: &generated.PostRegisterJSONRequestBody{
			Email:    helpers.ToPtr(generated.Email("test@gmail.com")),
			Password: helpers.ToPtr("testpassword"),
			UserType: helpers.ToPtr(generated.UserType(entity.RoleClient)),
		},
	})
	assert.NoError(t, err)

	okResp, ok := resp.(generated.PostRegister200JSONResponse)
	assert.True(t, ok)
	assert.NotNil(t, okResp.UserId)
}

func Test_RegisterAndLogin(t *testing.T) {
	cleanupDatabase(t)
	authHandler := authhandler.NewHandler(testContainer.GetTokenService(), testContainer.GetLogger(), testRepo)

	email := "auth-test@example.com"
	password := "secret123"

	t.Run("happy path: register then login", func(t *testing.T) {
		regResp, err := authHandler.PostRegister(testCtx, generated.PostRegisterRequestObject{
			Body: &generated.PostRegisterJSONRequestBody{
				Email:    helpers.ToPtr(generated.Email(email)),
				Password: helpers.ToPtr(password),
				UserType: helpers.ToPtr(generated.UserType(entity.RoleClient)),
			},
		})
		assert.NoError(t, err)
		okRegResp, ok := regResp.(generated.PostRegister200JSONResponse)
		assert.True(t, ok)
		assert.NotNil(t, okRegResp.UserId)

		loginResp, err := authHandler.PostLogin(testCtx, generated.PostLoginRequestObject{
			Body: &generated.PostLoginJSONRequestBody{
				Email:    helpers.ToPtr(generated.Email(email)),
				Password: helpers.ToPtr(password),
			},
		})
		assert.NoError(t, err)
		okLoginResp, ok := loginResp.(generated.PostLogin200JSONResponse)
		assert.True(t, ok)
		assert.NotNil(t, okLoginResp.Token)
		assert.NotEmpty(t, *okLoginResp.Token)
	})

	t.Run("login with wrong password", func(t *testing.T) {
		loginResp, err := authHandler.PostLogin(testCtx, generated.PostLoginRequestObject{
			Body: &generated.PostLoginJSONRequestBody{
				Email:    helpers.ToPtr(generated.Email(email)),
				Password: helpers.ToPtr("wrong-password"),
			},
		})
		assert.NoError(t, err)
		_, ok := loginResp.(generated.PostLogin400Response)
		assert.True(t, ok)
	})

	t.Run("login with unknown email", func(t *testing.T) {
		loginResp, err := authHandler.PostLogin(testCtx, generated.PostLoginRequestObject{
			Body: &generated.PostLoginJSONRequestBody{
				Email:    helpers.ToPtr(generated.Email("unknown@example.com")),
				Password: helpers.ToPtr(password),
			},
		})
		assert.NoError(t, err)
		_, ok := loginResp.(generated.PostLogin404Response)
		assert.True(t, ok)
	})

	t.Run("register with already used email", func(t *testing.T) {
		regResp, err := authHandler.PostRegister(testCtx, generated.PostRegisterRequestObject{
			Body: &generated.PostRegisterJSONRequestBody{
				Email:    helpers.ToPtr(generated.Email(email)),
				Password: helpers.ToPtr("another-password"),
				UserType: helpers.ToPtr(generated.UserType(entity.RoleClient)),
			},
		})
		assert.NoError(t, err)

		// Ответ на дубликат email собирается локальным неэкспортируемым типом
		// в пакете auth, поэтому сюда его нельзя сравнить через type assertion —
		// проверяем реальный HTTP-статус через Visit-метод интерфейса.
		rec := httptest.NewRecorder()
		err = regResp.VisitPostRegisterResponse(rec)
		assert.NoError(t, err)
		assert.Equal(t, 400, rec.Code)
	})
}

// Test_GetDummyLogin проверяет, что dummy-логин выдаёт токен для обоих
// типов пользователя, и что для неизвестного user_type приходит 500.
func Test_GetDummyLogin(t *testing.T) {
	authHandler := authhandler.NewHandler(testContainer.GetTokenService(), testContainer.GetLogger(), testRepo)

	t.Run("client", func(t *testing.T) {
		resp, err := authHandler.GetDummyLogin(testCtx, generated.GetDummyLoginRequestObject{
			Params: generated.GetDummyLoginParams{UserType: generated.Client},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.GetDummyLogin200JSONResponse)
		assert.True(t, ok)
		assert.NotNil(t, okResp.Token)
		assert.NotEmpty(t, *okResp.Token)
	})

	t.Run("moderator", func(t *testing.T) {
		resp, err := authHandler.GetDummyLogin(testCtx, generated.GetDummyLoginRequestObject{
			Params: generated.GetDummyLoginParams{UserType: generated.Moderator},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.GetDummyLogin200JSONResponse)
		assert.True(t, ok)
		assert.NotNil(t, okResp.Token)
		assert.NotEmpty(t, *okResp.Token)
	})

	t.Run("unknown user type", func(t *testing.T) {
		resp, err := authHandler.GetDummyLogin(testCtx, generated.GetDummyLoginRequestObject{
			Params: generated.GetDummyLoginParams{UserType: generated.UserType("ghost")},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.GetDummyLogin500JSONResponse)
		assert.True(t, ok)
	})
}
