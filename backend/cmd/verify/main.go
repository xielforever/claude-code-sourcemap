package main

import (
	"log"

	"github.com/oneit/backend/internal/config"
	"github.com/oneit/backend/internal/database"
	"github.com/oneit/backend/pkg/logger"
)

func main() {
	logger.Init()
	defer logger.Sync()

	config.Load()

	if err := database.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := database.Verify(); err != nil {
		log.Fatalf("Failed to verify database: %v", err)
	}

	log.Println("Verification completed successfully!")
}
