package app

import (
	"happman/internal/db"
	"happman/internal/repository/postgres"
	"happman/internal/service"
	"happman/internal/transport/http"
	"happman/internal/transport/http/dto"
	"happman/internal/transport/http/handlers"
)

func Run() {
	// --- validator ---
	dto.InitValidator()

	// --- DB ---
	dbConn := db.NewPostgres()

	// --- repositories ---
	clientRepo := postgres.NewClientRepo(dbConn)
	userRepo := postgres.NewUserRepo(dbConn)

	// --- services ---
	clientService := service.NewClientService(clientRepo)
	authService := service.NewAuthService(userRepo)

	// --- handlers ---
	clientHandler := handlers.NewClientHandler(clientService)
	authHandler := handlers.NewAuthHandler(authService)

	// --- router ---
	r := http.SetupRouter(authHandler, clientHandler)

	r.Run(":8080")
}
