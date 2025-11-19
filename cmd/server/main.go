package main

import (
	"chat_backend/internal/auth"
	"chat_backend/internal/config"
	"chat_backend/internal/database"
	"chat_backend/internal/router"
	"chat_backend/internal/user"
	"log"
)

func main() {
	cfg := config.LoadConfig()

	db := database.NewDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	if err := db.Gorm.AutoMigrate(&user.User{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	userService := user.NewService(db)
	authService := auth.NewService(userService, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	r := router.SetupRouter(authHandler)
	r.Run(":" + cfg.Port)
}
