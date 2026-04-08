package http

import (
	"happman/internal/auth"
	"happman/internal/transport/http/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handlers.AuthHandler,
	clientHandler *handlers.ClientHandler,
) *gin.Engine {

	r := gin.Default()

	r.Static("/", "./web")

	// 🔓 публичный
	r.POST("/login", authHandler.Login)

	// 🔒 защищённые
	api := r.Group("/")
	api.Use(auth.Middleware()) // 👈 ВОТ ОН
	{
		api.POST("/clients", clientHandler.Create)
		api.GET("/clients", clientHandler.List)
	}

	return r
}
