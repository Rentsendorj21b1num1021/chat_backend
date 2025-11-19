package router

import (
	"chat_backend/internal/auth"

	"github.com/gin-gonic/gin"
)

func SetupRouter(auth *auth.AuthHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/register", auth.Register)
	r.POST("/login", auth.Login)

	return r
}
