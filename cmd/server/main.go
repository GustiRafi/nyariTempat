package main

import (
	"nyariTempat/internal/config"
	"nyariTempat/internal/db"
	"nyariTempat/internal/handler"
	"nyariTempat/internal/repository"
	"nyariTempat/internal/router"
	"nyariTempat/internal/service"
)

func main() {
	cfg := config.LoadConfig()

	dbConn := db.Connect(cfg.DatabaseURL)
	defer dbConn.Close()

	// Initialize repositories
	placeRepo := &repository.PlaceRepository{DB: dbConn}
	userRepo := &repository.UserRepository{DB: dbConn}

	// Initialize services
	placeSvc := &service.PlaceService{Repo: placeRepo}
	userSvc := &service.UserService{Repo: userRepo}
	authSvc := &service.AuthService{
		UserRepo:  userRepo,
		JWTSecret: cfg.JWTSecret,
	}

	// Initialize handlers
	placeHandler := &handler.PlaceHandler{Service: placeSvc}
	authHandler := &handler.AuthHandler{AuthService: authSvc}
	adminHandler := &handler.AdminHandler{
		PlaceService: placeSvc,
		UserService:  userSvc,
	}

	// Setup router with all handlers
	handlers := &router.Handlers{
		PlaceHandler: placeHandler,
		AuthHandler:  authHandler,
		AdminHandler: adminHandler,
	}

	r := router.Setup(handlers, cfg.JWTSecret)
	r.Run(":8000")
}
