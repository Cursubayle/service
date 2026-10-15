//go:build integration

package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	flathandler "github.com/timurzdev/mentorship-test-task/internal/handler/flat"
	flatusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/flat"
)

func newFlatHandler() *flathandler.Handler {
	flatUsecase := flatusecases.NewUsecase(testRepo)
	return flathandler.NewHandler(flatUsecase, testContainer.GetLogger())
}

// Test_FlatHandler_CreateFlat проверяет саму ручку создания квартиры.
// В частности, здесь закрыт регрессионный кейс с валидацией ID при
// создании (ID не приходит от клиента, его назначает БД - хендлер не
// должен требовать его) и с ценой 0 (разрешена по api.yaml).
func Test_FlatHandler_CreateFlat(t *testing.T) {
	cleanupDatabase(t)
	flatHandler := newFlatHandler()

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Квартиры-хендлер улица, 1",
		Year:    2020,
	})
	assert.NoError(t, err)

	t.Run("nil body returns 400", func(t *testing.T) {
		resp, err := flatHandler.CreateFlat(testCtx, generated.PostFlatCreateRequestObject{})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatCreate400Response)
		assert.True(t, ok)
	})

	t.Run("successful creation without client-provided ID", func(t *testing.T) {
		resp, err := flatHandler.CreateFlat(testCtx, generated.PostFlatCreateRequestObject{
			Body: &generated.PostFlatCreateJSONRequestBody{
				HouseId: house.ID,
				Price:   3000000,
				Rooms:   2,
			},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.PostFlatCreate200JSONResponse)
		assert.True(t, ok)
		assert.Greater(t, okResp.Id, 0)
		assert.Equal(t, generated.Status(entity.StatusCreated), okResp.Status)
	})

	t.Run("price 0 is allowed", func(t *testing.T) {
		resp, err := flatHandler.CreateFlat(testCtx, generated.PostFlatCreateRequestObject{
			Body: &generated.PostFlatCreateJSONRequestBody{
				HouseId: house.ID,
				Price:   0,
				Rooms:   1,
			},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatCreate200JSONResponse)
		assert.True(t, ok)
	})

	t.Run("rooms 0 is invalid", func(t *testing.T) {
		resp, err := flatHandler.CreateFlat(testCtx, generated.PostFlatCreateRequestObject{
			Body: &generated.PostFlatCreateJSONRequestBody{
				HouseId: house.ID,
				Price:   1000000,
				Rooms:   0,
			},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatCreate400Response)
		assert.True(t, ok)
	})

	t.Run("house_id 0 is invalid", func(t *testing.T) {
		resp, err := flatHandler.CreateFlat(testCtx, generated.PostFlatCreateRequestObject{
			Body: &generated.PostFlatCreateJSONRequestBody{
				HouseId: 0,
				Price:   1000000,
				Rooms:   1,
			},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatCreate400Response)
		assert.True(t, ok)
	})
}

// Test_FlatHandler_UpdateFlat проверяет ручку обновления квартиры.
// Закрывает регрессионные кейсы: 404 при отсутствующей квартире (а не 400),
// и необязательность status (его отсутствие не должно быть ошибкой).
func Test_FlatHandler_UpdateFlat(t *testing.T) {
	cleanupDatabase(t)
	flatHandler := newFlatHandler()

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Обновление-хендлер улица, 1",
		Year:    2021,
	})
	assert.NoError(t, err)

	createdFlat, err := testRepo.CreateFlat(testCtx, entity.Flat{
		HouseID: house.ID,
		Price:   2000000,
		Rooms:   2,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)

	t.Run("nil body returns 400", func(t *testing.T) {
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatUpdate400Response)
		assert.True(t, ok)
	})

	t.Run("id 0 is invalid", func(t *testing.T) {
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{
			Body: &generated.PostFlatUpdateJSONRequestBody{Id: 0},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatUpdate400Response)
		assert.True(t, ok)
	})

	t.Run("non-existent flat returns 404, not 400", func(t *testing.T) {
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{
			Body: &generated.PostFlatUpdateJSONRequestBody{Id: 999999},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatUpdate404Response)
		assert.True(t, ok)
	})

	t.Run("missing status is a no-op, not an error", func(t *testing.T) {
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{
			Body: &generated.PostFlatUpdateJSONRequestBody{Id: createdFlat.ID},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.PostFlatUpdate200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, generated.Status(entity.StatusCreated), okResp.Status)
	})

	t.Run("invalid status value returns 400", func(t *testing.T) {
		badStatus := generated.Status("not-a-real-status")
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{
			Body: &generated.PostFlatUpdateJSONRequestBody{Id: createdFlat.ID, Status: &badStatus},
		})
		assert.NoError(t, err)
		_, ok := resp.(generated.PostFlatUpdate400Response)
		assert.True(t, ok)
	})

	t.Run("successful update", func(t *testing.T) {
		approved := generated.Status(entity.StatusApproved)
		resp, err := flatHandler.UpdateFlat(testCtx, generated.PostFlatUpdateRequestObject{
			Body: &generated.PostFlatUpdateJSONRequestBody{Id: createdFlat.ID, Status: &approved},
		})
		assert.NoError(t, err)
		okResp, ok := resp.(generated.PostFlatUpdate200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, generated.Status(entity.StatusApproved), okResp.Status)
	})
}
