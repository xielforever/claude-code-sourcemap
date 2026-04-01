package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/oneit/backend/internal/api"
	"github.com/oneit/backend/internal/config"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	config.Load()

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
