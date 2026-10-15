//go:build integration

// Пакет repository содержит интеграционные тесты для слоя repository —
// в отличие от tests/integration, здесь проверяются только прямые вызовы
// методов репозитория, без прохождения через хендлеры/usecase.
package repository

import (
	"context"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"github.com/timurzdev/mentorship-test-task/cmd"
	dbrepo "github.com/timurzdev/mentorship-test-task/internal/repository"
	"github.com/timurzdev/mentorship-test-task/migrations"
)

const envFilePath = "../../../deploy/local/.test.env"

var (
	testDB   *sqlx.DB
	testRepo *dbrepo.Repository
	testCtx  context.Context
)

// TestMain запускается один раз для всего этого пакета тестов.
// ВАЖНО: Для запуска интеграционных тестов требуется Docker
func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	godotenv.Load(envFilePath)

	container, closer, err := cmd.InitForTesting()
	if err != nil {
		panic(err)
	}
	defer closer()

	testCtx = container.GetContext()

	_, cleanupContainer, err := container.GetPostgresTestContainer()
	if err != nil {
		panic(err)
	}
	defer cleanupContainer()

	migrateConnStr, err := container.GetTestContainerMigrateConnectionString()
	if err != nil {
		panic(err)
	}

	migrator := migrations.NewMigrator(migrateConnStr)
	if err := migrator.MigrateUp(); err != nil {
		panic(err)
	}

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
	testRepo = dbrepo.NewRepository(conn)

	return m.Run()
}

// cleanupDatabase очищает таблицы перед каждым тестом
func cleanupDatabase(t *testing.T) {
	_, err := testDB.Exec("TRUNCATE TABLE house,flat,users,subscriptions,notification_outbox RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("failed to cleanup database: %v", err)
	}
}
