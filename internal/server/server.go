package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/configs"
	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/database"
)

type Server struct {
	port int

	db database.Service
}

func NewServer(cfg *configs.Config) *http.Server {
	port, _ := strconv.Atoi(cfg.Port)
	db := database.New(cfg)

	// Run database migrations on startup
	database.RunMigrations(db.GetDB())

	NewServer := &Server{
		port: port,

		db: db,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
