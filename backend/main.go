package main

import (
	"log"

	"knowledge-base/adapters/persistence"
	"knowledge-base/infrastructure/container"
	"knowledge-base/infrastructure/database"
	"knowledge-base/infrastructure/server"

	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting Knowledge Base API...")

	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Database connection successful")

	configRepo := persistence.NewConfigurationRepositoryImpl(db)
	if err := persistence.InitializeDefaultConfigs(configRepo); err != nil {
		log.Printf("Failed to initialize default configs: %v", err)
	}

	log.Println("=== Creating container ===")
	container := container.NewContainer(db)
	log.Println("=== Container created ===")

	r := server.NewServer()
	server.RegisterHealthRoutes(r)
	container.RegisterRoutes(r)

	server.Start(r)
}