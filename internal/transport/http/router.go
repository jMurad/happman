package http

import (
	"happman/internal/auth"
	"happman/internal/transport/http/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handlers.AuthHandler,
	vlessHandler *handlers.VlessHandler,
) *gin.Engine {

	r := gin.Default()

	r.Static("/", "./web")

	// публичный
	r.POST("/login", authHandler.Login)

	// защищённые
	api := r.Group("/")
	api.Use(auth.Middleware())
	{
		api.POST("/vless", vlessHandler.Create)
		api.GET("/vless", vlessHandler.List)
	}

	return r
}
