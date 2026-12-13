package database

import (
	"fmt"
	"log"

	"movie-reservation-system/internal/config"
	"movie-reservation-system/internal/users"
	"movie-reservation-system/internal/verifications"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort,
	)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(&users.User{})
	if err != nil {
		log.Fatalf("User migration failed: %v", err)
	}

	err = db.AutoMigrate(&verifications.Verification{})
	if err != nil {
		log.Fatalf("Verification migration failed: %v", err)
	}
}
