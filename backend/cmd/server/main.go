package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/oneit/backend/internal/api"
	"github.com/oneit/backend/internal/config"
	"github.com/oneit/backend/internal/database"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	config.Load()

	if err := database.Init(); err != nil {
		logger.Log.Fatal("Failed to initialize database", zap.Error(err))
	}

	if err := database.AutoMigrate(); err != nil {
		logger.Log.Fatal("Failed to run migrations", zap.Error(err))
	}

	if err := database.Seed(); err != nil {
		logger.Log.Fatal("Failed to seed data", zap.Error(err))
	}

	if config.AppConfig.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	api.SetupRouter(r)

	addr := fmt.Sprintf(":%s", config.AppConfig.Server.Port)
	logger.Log.Info("Starting server", zap.String("addr", addr))

	if err := r.Run(addr); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
