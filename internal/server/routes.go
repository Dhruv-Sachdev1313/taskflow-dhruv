package server

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/handler"
	mw "github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/middleware"
)

func (s *Server) RegisterRoutes() http.Handler {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"https://*", "http://*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// ── Public (no auth) ────────────────────────────────────────────
	e.GET("/", s.HelloWorldHandler)
	e.GET("/health", s.healthHandler)

	// ── Auth (public – no JWT required) ─────────────────────────────
	authHandler := handler.NewAuthHandler(s.rawDB, s.jwtSecret)
	authGroup := e.Group("/auth")
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)

	// ── Protected (JWT required) ────────────────────────────────────
	protected := e.Group("")
	protected.Use(mw.JWTAuth(s.jwtSecret))

	// Projects
	projectHandler := handler.NewProjectHandler(s.rawDB)
	protected.GET("/projects", projectHandler.List)
	protected.POST("/projects", projectHandler.Create)
	protected.GET("/projects/:id", projectHandler.Get)
	protected.PATCH("/projects/:id", projectHandler.Update)
	protected.DELETE("/projects/:id", projectHandler.Delete)
	protected.GET("/projects/:id/stats", projectHandler.Stats)

	// Tasks (nested under projects for create/list)
	taskHandler := handler.NewTaskHandler(s.rawDB)
	protected.GET("/projects/:id/tasks", taskHandler.List)
	protected.POST("/projects/:id/tasks", taskHandler.Create)

	// Tasks (top-level for update/delete)
	protected.PATCH("/tasks/:id", taskHandler.Update)
	protected.DELETE("/tasks/:id", taskHandler.Delete)

	return e
}

func (s *Server) HelloWorldHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "Hello World"})
}

func (s *Server) healthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, s.db.Health())
}
