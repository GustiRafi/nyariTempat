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

	repo := &repository.PlaceRepository{DB: dbConn}
	svc := &service.PlaceService{Repo: repo}
	h := &handler.PlaceHandler{Service: svc}

	r := router.Setup(h)
	r.Run(":8000")
}
