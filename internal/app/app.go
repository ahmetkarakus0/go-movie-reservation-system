package app

import (
	"movie-reservation-system/internal/auth"
	"movie-reservation-system/internal/config"
	"movie-reservation-system/internal/users"
	"movie-reservation-system/internal/verifications"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, cfg config.Config) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := router.Group("/api")

	// Verifications
	verificationRepo := verifications.NewRepository(db)

	// Auth
	userRepo := users.NewRepository(db)
	authService := auth.NewService(db, userRepo, verificationRepo, cfg.JWTSecret, cfg.JWTExpiry)
	authHandler := auth.NewHandler(authService)
	authHandler.RegisterRoutes(api.Group("/auth"))

	return router
}
