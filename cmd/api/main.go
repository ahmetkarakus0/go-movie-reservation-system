package main

import (
	"log"
	"movie-reservation-system/internal/app"
	"movie-reservation-system/internal/config"
	"movie-reservation-system/internal/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	database.Migrate(db)

	router := app.NewRouter(db, cfg)

	router.Run(":8000")
}
