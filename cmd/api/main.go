package main

import (
	"log/slog"
	"os"
	"time"

	"taskflow/internal/config"
	"taskflow/internal/database"
	"taskflow/internal/handler"
	"taskflow/internal/repository"
	"taskflow/internal/router"
	"taskflow/internal/security"
	"taskflow/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error(
			"application stopped",
			"error", err,
		)

		os.Exit(1)
	}
}

func run() error {
	// 1. Configuration

	cfg, err := config.Load()

	if err != nil {
		return err
	}

	// 2. Database

	db, err := database.Connect(cfg)

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()

	if err != nil {
		return err
	}

	defer sqlDB.Close()

	// 3. Migration

	if err := database.Migrate(db); err != nil {
		return err
	}

	// 4. Security

	jwtManager := security.NewJWTManager(
		cfg.JWTSecret,
		15*time.Minute,
	)

	// 5. Repositories

	userRepo := repository.NewUserRepository(db)

	projectRepo := repository.NewProjectRepository(db)

	taskRepo := repository.NewTaskRepository(db)

	// 6. Services

	authService := service.NewAuthService(
		userRepo,
		jwtManager,
	)

	projectService := service.NewProjectService(
		projectRepo,
		userRepo,
	)

	taskService := service.NewTaskService(
		taskRepo,
		projectService,
	)

	// 7. Handlers

	authHandler := handler.NewAuthHandler(
		authService,
	)

	projectHandler := handler.NewProjectHandler(
		projectService,
	)

	taskHandler := handler.NewTaskHandler(
		taskService,
	)

	// 8. Router

	r := router.New(
		authHandler,
		projectHandler,
		taskHandler,
		jwtManager,
	)

	// 9. Start Server

	slog.Info(
		"server starting",
		"port", cfg.AppPort,
	)

	return r.Run(":" + cfg.AppPort)
}
