package main

import (
	"log"
	"movie-reservation-system/internal/app"
	"movie-reservation-system/internal/config"
	"movie-reservation-system/internal/database"
	"movie-reservation-system/internal/users"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	err = db.AutoMigrate(&users.User{})
	if err != nil {
		log.Fatalf("User migration failed: %v", err)
	}

	router := app.NewRouter(db, cfg)

	router.Run(":8000")
}
