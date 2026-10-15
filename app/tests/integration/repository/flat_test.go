//go:build integration

package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/service/helpers"
)

func Test_CreateFlat(t *testing.T) {
	cleanupDatabase(t)
	createdHouse, err := testRepo.CreateHouse(testCtx, entity.House{
		Address:   "Тестовая улица, 1",
		Year:      2020,
		Developer: helpers.ToPtr("Тестовый застройщик"),
	})

	assert.NoError(t, err)

	createdFlat, err := testRepo.CreateFlat(testCtx, entity.Flat{
		HouseID: createdHouse.ID,
		Price:   5000000,
		Rooms:   2,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)
	assert.Equal(t, entity.StatusCreated, createdFlat.Status)

	var updatedAt time.Time
	err = testDB.Get(&updatedAt, "SELECT updated_at FROM house WHERE id = $1", createdHouse.ID)
	assert.NoError(t, err)
	assert.True(t, updatedAt.After(createdHouse.UpdatedAt))
}
