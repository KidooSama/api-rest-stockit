package main

import (
	"log/slog"
	"os"
	"strconv"

	"github.com/KidooSama/api-rest-stockit/internal/config"
	"github.com/KidooSama/api-rest-stockit/internal/database"
	"github.com/KidooSama/api-rest-stockit/internal/handlers"
	"github.com/KidooSama/api-rest-stockit/internal/repositories"
	"github.com/KidooSama/api-rest-stockit/internal/usecases"
)

// cadastrar listar users
// handler <- usecases/services <- repositories

func main() {

	cfg, err := config.Load()

	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("Failed to load connect to database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database connected!")
	_ = db

	port, err := strconv.Atoi(cfg.APIPort)
	if err != nil {
		slog.Error("Failed convert the API_PORT", "port", cfg.APIPort, "error", err)
		os.Exit(1)
	}

	repos := repositories.New()
	usecases := usecases.New(repos)
	handler := handlers.New(usecases)

	if err := handler.Listen(port); err != nil {
		slog.Error("Server Error", "error", err)
		os.Exit(1)
	}

}
