package main

import (
	"log"

	"knowledge-base/infrastructure/container"
	"knowledge-base/infrastructure/database"
	"knowledge-base/infrastructure/server"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Database connection successful")

	container := container.NewContainer(db)

	r := server.NewServer()
	container.RegisterRoutes(r)

	server.Start(r)
}
