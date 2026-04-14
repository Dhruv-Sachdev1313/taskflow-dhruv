package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/configs"
	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/database"
)

type Server struct {
	port      int
	db        database.Service
	rawDB     *sql.DB
	jwtSecret string
}

func NewServer(cfg *configs.Config) *http.Server {
	port, _ := strconv.Atoi(cfg.Port)
	db := database.New(cfg)

	// Run database migrations on startup
	database.RunMigrations(db.GetDB())

	s := &Server{
		port:      port,
		db:        db,
		rawDB:     db.GetDB(),
		jwtSecret: cfg.JWTSecret,
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", s.port),
		Handler:      s.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
