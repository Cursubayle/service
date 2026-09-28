package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/pkg/errors"
	"github.com/timurzdev/mentorship-test-task/cmd"
)

const (
	codeError = 1
)

func main() {
	_ = godotenv.Load("./deploy/local/.env")

	container, closer, err := cmd.Init()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize container: %v\n", err)
		os.Exit(codeError)
	}
	defer closer()

	log := container.GetLogger()
	ctx := container.GetContext()

	ctxFields := map[string]string{
		"path": "cmd/service/main.go",
		"name": "main",
	}

	ctx = log.WithFields(ctx, ctxFields)
	log.Info(ctx, "application starting")

	migrator := container.GetMigrator()
	err = migrator.MigrateUp()
	if err != nil {
		log.Error(ctx, errors.Wrap(err, "error during migration"))
		os.Exit(codeError)
	}

	log.Info(ctx, "successful migration")

	server := container.GetServer()
	go func() {
		log.Info(ctx, fmt.Sprintf("starting server on %s", container.GetServerAddress()))
		server.Run(ctx)
	}()

	notifierCtx, cancelNotifier := context.WithCancel(ctx)
	defer cancelNotifier()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		notifier := container.GetNotifierUsecase()
		notifier.Run(notifierCtx)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info(ctx, "shutting down server...")

	cancelNotifier()
	wg.Wait()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
		log.Error(ctx, fmt.Errorf("server forced to shutdown: %w", shutdownErr))
	}

	log.Info(ctx, "server stopped")
}
