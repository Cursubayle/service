//go:build integration

package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	househandler "github.com/timurzdev/mentorship-test-task/internal/handler/house"
	"github.com/timurzdev/mentorship-test-task/internal/service/helpers"
	"github.com/timurzdev/mentorship-test-task/internal/service/roles"
	houseusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/house"
)

func newHouseHandler() *househandler.Handler {
	houseUsecase := houseusecases.NewUsecase(testRepo)
	return househandler.NewHandler(houseUsecase, testContainer.GetLogger(), testContainer.GetRolesProvider())
}

// Test_HouseHandler_CreateHouse проверяет саму ручку создания дома:
// пустое тело, успешное создание и дубликат адреса (без обращения к
// репозиторию напрямую, минуя хендлер).
func Test_HouseHandler_CreateHouse(t *testing.T) {
	cleanupDatabase(t)
	houseHandler := newHouseHandler()

	t.Run("nil body returns 400", func(t *testing.T) {
		resp, err := houseHandler.CreateHouse(testCtx, generated.PostHouseCreateRequestObject{})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostHouseCreate400Response)
		assert.True(t, ok)
	})

	t.Run("successful creation", func(t *testing.T) {
		resp, err := houseHandler.CreateHouse(testCtx, generated.PostHouseCreateRequestObject{
			Body: &generated.PostHouseCreateJSONRequestBody{
				Address:   "Хендлер-тест улица, 1",
				Year:      2020,
				Developer: helpers.ToPtr("Тестовый застройщик"),
			},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.PostHouseCreate200JSONResponse)
		assert.True(t, ok)
		assert.Greater(t, okResp.Id, 0)
	})

	t.Run("duplicate address returns 400", func(t *testing.T) {
		body := &generated.PostHouseCreateJSONRequestBody{
			Address: "Дубликат улица, 2",
			Year:    2021,
		}
		_, err := houseHandler.CreateHouse(testCtx, generated.PostHouseCreateRequestObject{Body: body})
		assert.NoError(t, err)

		resp, err := houseHandler.CreateHouse(testCtx, generated.PostHouseCreateRequestObject{Body: body})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostHouseCreate400Response)
		assert.True(t, ok)
	})
}

// Test_HouseHandler_GetFlats проверяет, что клиент видит только approved
// квартиры, а модератор - все, независимо от статуса.
func Test_HouseHandler_GetFlats(t *testing.T) {
	cleanupDatabase(t)
	houseHandler := newHouseHandler()

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Квартиры улица, 1",
		Year:    2020,
	})
	assert.NoError(t, err)

	statuses := []entity.Status{entity.StatusCreated, entity.StatusApproved, entity.StatusDeclined, entity.StatusOnModeration}
	for i, status := range statuses {
		_, err = testRepo.CreateFlat(testCtx, entity.Flat{
			HouseID: house.ID,
			Price:   1000000 * (i + 1),
			Rooms:   i + 1,
			Status:  status,
		})
		assert.NoError(t, err)
	}

	t.Run("client sees only approved", func(t *testing.T) {
		ctx := roles.SetRoleAndUserID(testCtx, entity.RoleClient, "client-id")
		resp, err := houseHandler.GetFlats(ctx, generated.GetHouseIdRequestObject{Id: house.ID})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.GetHouseId200JSONResponse)
		assert.True(t, ok)
		assert.Len(t, okResp.Flats, 1)
		assert.Equal(t, generated.Status(entity.StatusApproved), okResp.Flats[0].Status)
	})

	t.Run("moderator sees all statuses", func(t *testing.T) {
		ctx := roles.SetRoleAndUserID(testCtx, entity.RoleModerator, "moderator-id")
		resp, err := houseHandler.GetFlats(ctx, generated.GetHouseIdRequestObject{Id: house.ID})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.GetHouseId200JSONResponse)
		assert.True(t, ok)
		assert.Len(t, okResp.Flats, len(statuses))
	})

	t.Run("missing role in context returns 500", func(t *testing.T) {
		resp, err := houseHandler.GetFlats(testCtx, generated.GetHouseIdRequestObject{Id: house.ID})
		assert.NoError(t, err)
		_, ok := resp.(generated.GetHouseId500JSONResponse)
		assert.True(t, ok)
	})
}

func Test_HouseHandler_Subscribe(t *testing.T) {
	cleanupDatabase(t)

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Handler Street, 3",
		Year:    2022,
	})
	assert.NoError(t, err)

	houseHandler := newHouseHandler()

	email := generated.Email("handler-subscriber@gmail.com")

	resp, err := houseHandler.Subscribe(testCtx, generated.PostHouseIdSubscribeRequestObject{
		Id:   house.ID,
		Body: &generated.PostHouseIdSubscribeJSONRequestBody{Email: email},
	})
	assert.NoError(t, err)
	_, ok := resp.(generated.PostHouseIdSubscribe200Response)
	assert.True(t, ok)

	resp, err = houseHandler.Subscribe(testCtx, generated.PostHouseIdSubscribeRequestObject{
		Id:   house.ID,
		Body: &generated.PostHouseIdSubscribeJSONRequestBody{Email: email},
	})
	assert.NoError(t, err)
	_, ok = resp.(generated.PostHouseIdSubscribe400Response)
	assert.True(t, ok)
}
