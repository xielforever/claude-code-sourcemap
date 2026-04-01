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

	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if err := database.Seed(); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	log.Println("Data seeded successfully!")
}
