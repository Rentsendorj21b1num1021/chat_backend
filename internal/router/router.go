package router

import (
	"chat_backend/internal/auth"
	"chat_backend/internal/message"

	"github.com/gin-gonic/gin"
)

func SetupRouter(authHandler *auth.AuthHandler, msgHandler *message.Handler, jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	protected := r.Group("/")
	protected.Use(auth.AuthMiddleware(jwtSecret))
	protected.POST("/messages", msgHandler.SendMessage)
	protected.GET("/messages", msgHandler.GetMessages)

	return r
}
