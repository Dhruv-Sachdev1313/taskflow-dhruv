package handler

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/models"
)

type ProjectHandler struct {
	db *sql.DB
}

func NewProjectHandler(db *sql.DB) *ProjectHandler {
	return &ProjectHandler{db: db}
}

func (h *ProjectHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(string)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var totalCount int
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT COUNT(DISTINCT p.id) FROM projects p
		 LEFT JOIN tasks t ON t.project_id = p.id
		 WHERE p.owner_id = $1 OR t.assignee_id = $1`, userID,
	).Scan(&totalCount)
	if err != nil {
		slog.Error("failed to count projects", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	rows, err := h.db.QueryContext(c.Request().Context(),
		`SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		 FROM projects p
		 LEFT JOIN tasks t ON t.project_id = p.id
		 WHERE p.owner_id = $1 OR t.assignee_id = $1
		 ORDER BY p.created_at DESC
		 LIMIT $2 OFFSET $3`, userID, limit, offset,
	)
	if err != nil {
		slog.Error("failed to list projects", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			slog.Error("failed to scan project", "error", err)
			return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
		}
		projects = append(projects, p)
	}

	return c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       projects,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
	})
}

func (h *ProjectHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req models.CreateProjectRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "validation failed",
			Fields: map[string]string{"name": "is required"},
		})
	}

	var p models.Project
	err := h.db.QueryRowContext(c.Request().Context(),
		`INSERT INTO projects (name, description, owner_id) VALUES ($1, $2, $3)
		 RETURNING id, name, description, owner_id, created_at`,
		req.Name, req.Description, userID,
	).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		slog.Error("failed to create project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("project created", "project_id", p.ID, "user_id", userID)
	return c.JSON(http.StatusCreated, p)
}

func (h *ProjectHandler) Get(c echo.Context) error {
	projectID := c.Param("id")

	var p models.Project
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`,
		projectID,
	).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
		}
		slog.Error("failed to get project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	rows, err := h.db.QueryContext(c.Request().Context(),
		`SELECT id, title, description, status, priority, project_id, assignee_id, created_by, due_date, created_at, updated_at
		 FROM tasks WHERE project_id = $1 ORDER BY created_at DESC`, projectID,
	)
	if err != nil {
		slog.Error("failed to list tasks for project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.ProjectID, &t.AssigneeID, &t.CreatedBy, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			slog.Error("failed to scan task", "error", err)
			return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
		}
		tasks = append(tasks, t)
	}

	return c.JSON(http.StatusOK, models.ProjectWithTasks{Project: p, Tasks: tasks})
}

func (h *ProjectHandler) Update(c echo.Context) error {
	userID := c.Get("user_id").(string)
	projectID := c.Param("id")

	var ownerID string
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT owner_id FROM projects WHERE id = $1`, projectID,
	).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
		}
		slog.Error("failed to get project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	if ownerID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "only the project owner can update this project"})
	}

	var req models.UpdateProjectRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid request body"})
	}

	var p models.Project
	err = h.db.QueryRowContext(c.Request().Context(),
		`UPDATE projects SET
			name = COALESCE($1, name),
			description = COALESCE($2, description)
		 WHERE id = $3
		 RETURNING id, name, description, owner_id, created_at`,
		req.Name, req.Description, projectID,
	).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		slog.Error("failed to update project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("project updated", "project_id", p.ID, "user_id", userID)
	return c.JSON(http.StatusOK, p)
}

func (h *ProjectHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(string)
	projectID := c.Param("id")

	var ownerID string
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT owner_id FROM projects WHERE id = $1`, projectID,
	).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
		}
		slog.Error("failed to get project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	if ownerID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "only the project owner can delete this project"})
	}

	_, err = h.db.ExecContext(c.Request().Context(),
		`DELETE FROM projects WHERE id = $1`, projectID,
	)
	if err != nil {
		slog.Error("failed to delete project", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("project deleted", "project_id", projectID, "user_id", userID)
	return c.NoContent(http.StatusNoContent)
}

func (h *ProjectHandler) Stats(c echo.Context) error {
	projectID := c.Param("id")

	var exists bool
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1)`, projectID,
	).Scan(&exists)
	if err != nil || !exists {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
	}

	statusCounts := make(map[string]int)
	rows, err := h.db.QueryContext(c.Request().Context(),
		`SELECT status, COUNT(*) FROM tasks WHERE project_id = $1 GROUP BY status`, projectID,
	)
	if err != nil {
		slog.Error("failed to get status counts", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err == nil {
			statusCounts[status] = count
		}
	}

	assigneeCounts := make(map[string]int)
	rows2, err := h.db.QueryContext(c.Request().Context(),
		`SELECT COALESCE(u.name, 'unassigned'), COUNT(*)
		 FROM tasks t LEFT JOIN users u ON t.assignee_id = u.id
		 WHERE t.project_id = $1
		 GROUP BY u.name`, projectID,
	)
	if err != nil {
		slog.Error("failed to get assignee counts", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}
	defer rows2.Close()
	for rows2.Next() {
		var name string
		var count int
		if err := rows2.Scan(&name, &count); err == nil {
			assigneeCounts[name] = count
		}
	}

	return c.JSON(http.StatusOK, models.ProjectStats{
		StatusCounts:   statusCounts,
		AssigneeCounts: assigneeCounts,
	})
}
