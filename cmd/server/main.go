package main

import (
	"chat_backend/internal/auth"
	"chat_backend/internal/config"
	"chat_backend/internal/database"
	"chat_backend/internal/message"
	"chat_backend/internal/router"
	"chat_backend/internal/user"
	"log"
)

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Connect DB
	db := database.NewDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	// Auto-migrate tables
	if err := db.Gorm.AutoMigrate(&user.User{}, &message.Message{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize services
	userService := user.NewService(db)
	authService := auth.NewService(userService, cfg.JWTSecret)
	messageService := message.NewService(db)

	// Initialize handlers
	authHandler := auth.NewHandler(authService)
	messageHandler := message.NewHandler(messageService)

	// Setup router with middleware + message routes
	r := router.SetupRouter(authHandler, messageHandler, cfg.JWTSecret)

	// Run server
	r.Run(":" + cfg.Port)
}
