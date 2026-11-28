package database

import (
	"context"
	"fmt"
	"time"

	"taskflow/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})

	if err != nil {
		return nil, fmt.Errorf(
			"open database: %w", err,
		)
	}

	sqlDB, err := db.DB()

	if err != nil {
		return nil, fmt.Errorf(
			"get database pool: %w", err,
		)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()

		return nil, fmt.Errorf(
			"ping database: %w", err,
		)
	}

	return db, nil
}
