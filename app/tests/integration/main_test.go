//go:build integration

// В этом пакете мы пишем интеграционные тесты для слоя usecase и для хендлеров.
// Чисто репозиторные тесты (без usecase/хендлеров) вынесены в tests/integration/repository.
// В будущем нам понадобитмя использовать фикстуры(скрипты для наполнения базы тестовыми данными),
// fixtureManager нужно будет реализовать самостоятельно по аналогии с migrator
package integration

import (
	"context"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/cmd"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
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
	assert.Equal(t, 6000000, updatedFlat.Price)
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
