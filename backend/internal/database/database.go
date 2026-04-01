package database

import (
	"fmt"

	"github.com/oneit/backend/internal/config"
	"github.com/oneit/backend/internal/models"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() error {
	var err error

	dsn := config.AppConfig.Database.DSN
	if dsn == "" {
		dsn = "oneit.db"
	}

	logger.Log.Info("Connecting to database", zap.String("dsn", dsn))

	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	logger.Log.Info("Database connected successfully")
	return nil
}

func AutoMigrate() error {
	logger.Log.Info("Running database migrations")

	err := DB.AutoMigrate(
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.User{},
		&models.Announcement{},
		&models.AnnouncementRead{},
		&models.ServiceRequest{},
		&models.RequestComment{},
		&models.SSOConfig{},
		&models.UserSSOMapping{},
	)

	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	logger.Log.Info("Database migrations completed")
	return nil
}
