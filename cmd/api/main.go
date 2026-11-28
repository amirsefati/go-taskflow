package main

import (
	"log/slog"
	"os"

	"taskflow/internal/config"
	"taskflow/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config error", "error", err)
		os.Exit(1)
	}

	db, err := database.Connect(cfg)

	if err != nil {
		slog.Error("database error", "error", err)
		os.Exit(1)
	}

	sqlDB, err := db.DB()

	if err != nil {
		slog.Error("database pool error", "error", err)
		os.Exit(1)
	}

	defer sqlDB.Close()

	if err := database.Migrate(db); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}

	slog.Info("database connected successfully")
	slog.Info("migration completed successfully")
}
