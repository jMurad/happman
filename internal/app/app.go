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
	vlessRepo := postgres.NewVlessRepo(dbConn)
	userRepo := postgres.NewUserRepo(dbConn)

	// --- services ---
	vlessService := service.NewVlessService(vlessRepo)
	authService := service.NewAuthService(userRepo)

	// --- handlers ---
	vlessHandler := handlers.NewVlessHandler(vlessService)
	authHandler := handlers.NewAuthHandler(authService)

	// --- router ---
	r := http.SetupRouter(authHandler, vlessHandler)

	r.Run(":8080")
}
