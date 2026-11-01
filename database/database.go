package database

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
)

// Initialize creates and configures the database schema.
func Initialize() (*gorm.DB, error) {
	gormLogger := logger.Default.LogMode(logger.Info)

	db, err := gorm.Open(sqlite.Open("./ipam.db"), &gorm.Config{
		Logger:         gormLogger,
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("database migrations completed")

	return db, nil
}

// runMigrations automatically migrates the database schema.
func runMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Organization{},
		&model.Network{},
		&model.Subnet{},
		&model.IP{},
	); err != nil {
		return err
	}

	return nil
}
