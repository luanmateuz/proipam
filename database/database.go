package database

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/luanmateuz/proipam/config"
	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
)

const slowQueryThreshold = 200 * time.Millisecond

// Initialize creates and configures the database schema.
func Initialize(config config.Database, log *slog.Logger) (*gorm.DB, error) {
	if log == nil {
		log = slog.Default()
	}

	db, err := gorm.Open(sqlite.Open(dsn(config.Path)), &gorm.Config{
		Logger:         gormLogger(log),
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info(
		"database migrations completed",
		slog.String("path", config.Path),
	)

	return db, nil
}

func dsn(path string) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}

	return path + separator + "_txlock=immediate&_foreign_keys=on"
}

func gormLogger(log *slog.Logger) logger.Interface {
	level := logger.Warn
	if log.Enabled(context.Background(), slog.LevelDebug) {
		level = logger.Info
	}

	return logger.NewSlogLogger(log, logger.Config{
		LogLevel:                  level,
		SlowThreshold:             slowQueryThreshold,
		ParameterizedQueries:      true,
		IgnoreRecordNotFoundError: true,
	})
}

// runMigrations automatically migrates the database schema.
func runMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Organization{},
		&model.Network{},
		&model.Subnet{},
		&model.IP{},
		&model.IPDiscovery{},
		&model.Admin{},
		&model.AuditLog{},
	); err != nil {
		return err
	}

	return nil
}
