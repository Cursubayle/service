//go:build integration

// В этом пакете мы пишем интеграционные тесты для слоя repository или же для слоя usecase
// В будущем нам понадобитмя использовать фикстуры(скрипты для наполнения базы тестовыми данными),
// fixtureManager нужно будет реализовать самостоятельно по аналогии с migrator
package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/cmd"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	authhandler "github.com/timurzdev/mentorship-test-task/internal/handler/auth"
	"github.com/timurzdev/mentorship-test-task/internal/repository"
	"github.com/timurzdev/mentorship-test-task/internal/service/helpers"
	"github.com/timurzdev/mentorship-test-task/migrations"
)

const (
	envFilePath = "../../deploy/local/.test.env"
)

var (
	// Глобальные переменные для хранения контейнера и соединения
	testContainer *cmd.Container
	testDB        *sqlx.DB
	testRepo      *repository.Repository
	testCtx       context.Context
)

type FixtureManager struct {
	repo *repository.Repository
}

func NewFixtureManager(repo *repository.Repository) *FixtureManager {
	return &FixtureManager{
		repo: repo,
	}
}

// TestMain запускается один раз для всего пакета тестов
// ВАЖНО: Для запуска интеграционных тестов требуется Docker
func TestMain(m *testing.M) {
	// os.Exit обрывает процесс немедленно, минуя все defer, зарегистрированные
	// в этой функции - поэтому вся подготовка и defer-очистка вынесены в run,
	// а os.Exit вызывается уже после того, как run полностью отработала и все
	// её defer успели выполниться при обычном return.
	os.Exit(run(m))
}

func run(m *testing.M) int {
	// Загружаем переменные окружения
	godotenv.Load(envFilePath)

	// Создаем контейнер один раз для всех тестов
	container, closer, err := cmd.InitForTesting()
	if err != nil {
		panic(err)
	}
	defer closer()

	testContainer = container
	testCtx = container.GetContext()

	// Запускаем PostgreSQL контейнер один раз
	_, cleanupContainer, err := container.GetPostgresTestContainer()
	if err != nil {
		panic(err)
	}
	defer cleanupContainer()

	// Получаем строку подключения для миграций
	migrateConnStr, err := container.GetTestContainerMigrateConnectionString()
	if err != nil {
		panic(err)
	}

	// Создаем мигратор и применяем миграции один раз
	migrator := migrations.NewMigrator(migrateConnStr)
	if err := migrator.MigrateUp(); err != nil {
		panic(err)
	}

	// Создаем подключение к testcontainer postgres
	connStr, err := container.GetTestContainerConnectionString()
	if err != nil {
		panic(err)
	}

	conn, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	testDB = conn
	testRepo = repository.NewRepository(conn)

	// Запускаем тесты
	return m.Run()
}

// cleanupDatabase очищает таблицы перед каждым тестом
func cleanupDatabase(t *testing.T) {
	_, err := testDB.Exec("TRUNCATE TABLE house,flat,users,subscriptions,notification_outbox RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("failed to cleanup database: %v", err)
	}
}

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
			name: "fail on duplicate address",
			house: entity.House{
				Address:   "Duplicate Address Test, 123",
				Year:      2000,
				Developer: helpers.ToPtr("Test Developer"),
			},
			wantErr: false, // первое создание должно пройти успешно
		},
		{
			name: "fail with empty address",
			house: entity.House{
				Address:   "",
				Year:      2000,
				Developer: helpers.ToPtr("Developer"),
			},
			wantErr:     false, // TODO: должно быть true когда валидация будет реализована
			expectedErr: entity.ErrorCreatingHouse,
		},
		{
			name: "fail with short address",
			house: entity.House{
				Address:   "abc",
				Year:      2000,
				Developer: nil,
			},
			wantErr:     false, // TODO: должно быть true когда валидация будет реализована
			expectedErr: entity.ErrorCreatingHouse,
		},
		{
			name: "fail with invalid year (too old)",
			house: entity.House{
				Address:   "Старинная улица, 99",
				Year:      1800,
				Developer: nil,
			},
			wantErr:     false, // TODO: должно быть true когда валидация будет реализована
			expectedErr: entity.ErrorCreatingHouse,
		},
		{
			name: "boundary case - minimum valid year",
			house: entity.House{
				Address:   "Историческая площадь, 1",
				Year:      1900,
				Developer: helpers.ToPtr("Старая компания"),
			},
			wantErr: false,
		},
		{
			name: "boundary case - minimum address length",
			house: entity.House{
				Address:   "ул.50",
				Year:      2000,
				Developer: nil,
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

func Test_UpdateFlat(t *testing.T) {
	cleanupDatabase(t)
	createdHouse, err := testRepo.CreateHouse(testCtx, entity.House{
		Address:   "Тестовая улица, 2",
		Year:      2021,
		Developer: helpers.ToPtr("Тестовый застройщик 2"),
	})

	assert.NoError(t, err)

	createdFlat, err := testRepo.CreateFlat(testCtx, entity.Flat{
		HouseID: createdHouse.ID,
		Price:   6000000,
		Rooms:   3,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)
	assert.Equal(t, entity.StatusCreated, createdFlat.Status)

	createdFlat.Status = entity.StatusApproved
	updatedFlat, err := testRepo.UpdateFlat(testCtx, *createdFlat)
	assert.NoError(t, err)
	assert.Equal(t, entity.StatusApproved, updatedFlat.Status)
	assert.Equal(t, createdHouse.ID, updatedFlat.HouseID)
	assert.Equal(t, 6000000.0, updatedFlat.Price)
	assert.Equal(t, 3, updatedFlat.Rooms)
}

func (fm *FixtureManager) SeedHouseWithFlats(ctx context.Context, house entity.House, flats []entity.Flat) (*entity.House, []entity.Flat, error) {
	createdHouse, err := fm.repo.CreateHouse(ctx, house)
	if err != nil {
		return nil, nil, err
	}

	created := make([]entity.Flat, 0, len(flats))
	for _, f := range flats {
		f.HouseID = createdHouse.ID
		cf, err := fm.repo.CreateFlat(ctx, f)
		if err != nil {
			return nil, nil, err
		}
		created = append(created, *cf)
	}
	return createdHouse, created, nil
}

func Test_GetFlatsByHouseID(t *testing.T) {
	cleanupDatabase(t)
	fm := NewFixtureManager(testRepo)

	createdHouse, _, err := fm.SeedHouseWithFlats(testCtx, entity.House{
		Address:   "Тестовая улица, 3",
		Year:      2022,
		Developer: helpers.ToPtr("Тестовый застройщик 3"),
	}, []entity.Flat{
		{Price: 1000000, Rooms: 1, Status: entity.StatusCreated},
		{Price: 2000000, Rooms: 2, Status: entity.StatusApproved},
		{Price: 3000000, Rooms: 3, Status: entity.StatusDeclined},
		{Price: 4000000, Rooms: 4, Status: entity.StatusOnModeration},
	})
	assert.NoError(t, err)

	approved := entity.StatusApproved
	clientFlats, err := testRepo.GetFlatsByHouseID(testCtx, createdHouse.ID, &approved)
	assert.NoError(t, err)
	assert.Len(t, clientFlats, 1)
	assert.Equal(t, entity.StatusApproved, clientFlats[0].Status)

	moderatorFlats, err := testRepo.GetFlatsByHouseID(testCtx, createdHouse.ID, nil)
	assert.NoError(t, err)
	assert.Len(t, moderatorFlats, 4)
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

func Test_Subscription(t *testing.T) {
	cleanupDatabase(t)

	houseA, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "House A, 1",
		Year:    2020,
	})
	assert.NoError(t, err)

	err = testRepo.CreateSubscription(testCtx, houseA.ID, "user@gmail.com")
	assert.NoError(t, err)
	err = testRepo.CreateSubscription(testCtx, houseA.ID, "user@gmail.com")
	assert.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrorSubscriptionAlreadyExists)

	houseB, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "House B, 2",
		Year:    2021,
	})
	assert.NoError(t, err)

	// тот же email, но другой дом - конфликта быть не должно
	err = testRepo.CreateSubscription(testCtx, houseB.ID, "user@gmail.com")
	assert.NoError(t, err)

	// подписка на несуществующий house_id - ошибка нарушения foreign key
	err = testRepo.CreateSubscription(testCtx, 999999, "ghost@gmail.com")
	assert.Error(t, err)
}
