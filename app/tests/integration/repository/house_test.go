//go:build integration

package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/service/helpers"
)

func Test_CreateHouse(t *testing.T) {
	type testcase struct {
		name        string
		house       entity.House
		wantErr     bool
		expectedErr error
	}

	testcases := []testcase{
		{
			name: "successful house creation with developer",
			house: entity.House{
				Address:   "Лесная улица, 7, Москва, 125196",
				Year:      2020,
				Developer: helpers.ToPtr("ПИК"),
			},
			wantErr: false,
		},
		{
			name: "successful house creation without developer",
			house: entity.House{
				Address:   "Тверская улица, 1, Москва, 125009",
				Year:      1950,
				Developer: nil,
			},
			wantErr: false,
		},
		{
			name: "fail with invalid year (too old)",
			house: entity.House{
				Address:   "Старинная улица, 99",
				Year:      -100,
				Developer: nil,
			},
			wantErr:     true,
			expectedErr: entity.ErrorCreatingHouse,
		},
		{
			name: "boundary case - minimum valid year",
			house: entity.House{
				Address:   "Историческая площадь, 1",
				Year:      0,
				Developer: helpers.ToPtr("Старая компания"),
			},
			wantErr: false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			// Очищаем БД перед каждым тестом
			cleanupDatabase(t)

			// Используем глобальный репозиторий и контекст
			_, err := testRepo.CreateHouse(testCtx, tc.house)
			if tc.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_CreateHouse_DuplicateAddress(t *testing.T) {
	// Очищаем БД перед тестом
	cleanupDatabase(t)

	// Создаем первый дом
	firstHouse := entity.House{
		Address:   "Уникальный адрес для теста",
		Year:      2010,
		Developer: helpers.ToPtr("Застройщик"),
	}

	createdHouse, err := testRepo.CreateHouse(testCtx, firstHouse)
	assert.NoError(t, err)
	assert.NotNil(t, createdHouse)
	assert.Greater(t, createdHouse.ID, 0)

	// Пытаемся создать второй дом с тем же адресом
	duplicateHouse := entity.House{
		Address:   "Уникальный адрес для теста", // тот же адрес
		Year:      2015,                         // другой год
		Developer: helpers.ToPtr("Другой застройщик"),
	}

	_, err = testRepo.CreateHouse(testCtx, duplicateHouse)
	assert.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrorCreatingHouse)
}
