package main

import (
	"log"
	"movie-reservation-system/internal/config"
	"movie-reservation-system/internal/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config := config.Load()

	db, err := database.ConnectDB(config)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	_ = db

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.Run(":8000")
}
