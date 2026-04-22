package main

import (
	"log"

	"knowledge-base/adapters/persistence"
	"knowledge-base/infrastructure/container"
	"knowledge-base/infrastructure/database"
	"knowledge-base/infrastructure/server"
)

func main() {
	log.Println("Starting Knowledge Base API...")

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

	container := container.NewContainer(db)

	r := server.NewServer()
	container.RegisterRoutes(r)

	server.Start(r)
}
