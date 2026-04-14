package handler

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/Dhruv-Sachdev1313/taskflow-Dhruv/internal/models"
)

type TaskHandler struct {
	db *sql.DB
}

func NewTaskHandler(db *sql.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

var validStatuses = map[string]bool{"todo": true, "in_progress": true, "done": true}
var validPriorities = map[string]bool{"low": true, "medium": true, "high": true}

func (h *TaskHandler) List(c echo.Context) error {
	projectID := c.Param("id")

	var exists bool
	if err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1)`, projectID,
	).Scan(&exists); err != nil || !exists {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	where := "WHERE t.project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if status := c.QueryParam("status"); status != "" {
		where += fmt.Sprintf(" AND t.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if assignee := c.QueryParam("assignee"); assignee != "" {
		where += fmt.Sprintf(" AND t.assignee_id = $%d", argIdx)
		args = append(args, assignee)
		argIdx++
	}

	var totalCount int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tasks t %s", where)
	if err := h.db.QueryRowContext(c.Request().Context(), countQuery, args...).Scan(&totalCount); err != nil {
		slog.Error("failed to count tasks", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	query := fmt.Sprintf(
		`SELECT t.id, t.title, t.description, t.status, t.priority, t.project_id,
		        t.assignee_id, t.created_by, t.due_date, t.created_at, t.updated_at
		 FROM tasks t %s ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, limit, offset)

	rows, err := h.db.QueryContext(c.Request().Context(), query, args...)
	if err != nil {
		slog.Error("failed to list tasks", "error", err)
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

	return c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       tasks,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
	})
}

func (h *TaskHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(string)
	projectID := c.Param("id")

	var exists bool
	if err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1)`, projectID,
	).Scan(&exists); err != nil || !exists {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
	}

	var req models.CreateTaskRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid request body"})
	}

	fields := make(map[string]string)
	if req.Title == "" {
		fields["title"] = "is required"
	}
	if req.Status != nil && !validStatuses[*req.Status] {
		fields["status"] = "must be one of: todo, in_progress, done"
	}
	if req.Priority != nil && !validPriorities[*req.Priority] {
		fields["priority"] = "must be one of: low, medium, high"
	}
	if len(fields) > 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "validation failed", Fields: fields})
	}

	status := "todo"
	if req.Status != nil {
		status = *req.Status
	}
	priority := "medium"
	if req.Priority != nil {
		priority = *req.Priority
	}

	var t models.Task
	err := h.db.QueryRowContext(c.Request().Context(),
		`INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, created_by, due_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, title, description, status, priority, project_id, assignee_id, created_by, due_date, created_at, updated_at`,
		req.Title, req.Description, status, priority, projectID, req.AssigneeID, userID, req.DueDate,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.ProjectID, &t.AssigneeID, &t.CreatedBy, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		slog.Error("failed to create task", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("task created", "task_id", t.ID, "project_id", projectID, "user_id", userID)
	return c.JSON(http.StatusCreated, t)
}

func (h *TaskHandler) Update(c echo.Context) error {
	taskID := c.Param("id")

	var existing models.Task
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT id, title, description, status, priority, project_id, assignee_id, created_by, due_date, created_at, updated_at
		 FROM tasks WHERE id = $1`, taskID,
	).Scan(&existing.ID, &existing.Title, &existing.Description, &existing.Status, &existing.Priority,
		&existing.ProjectID, &existing.AssigneeID, &existing.CreatedBy, &existing.DueDate, &existing.CreatedAt, &existing.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
		}
		slog.Error("failed to get task", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	var req models.UpdateTaskRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid request body"})
	}

	fields := make(map[string]string)
	if req.Status != nil && !validStatuses[*req.Status] {
		fields["status"] = "must be one of: todo, in_progress, done"
	}
	if req.Priority != nil && !validPriorities[*req.Priority] {
		fields["priority"] = "must be one of: low, medium, high"
	}
	if len(fields) > 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "validation failed", Fields: fields})
	}

	sets := []string{}
	args := []any{}
	argIdx := 1

	if req.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *req.Title)
		argIdx++
	}
	if req.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Status != nil {
		sets = append(sets, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *req.Status)
		argIdx++
	}
	if req.Priority != nil {
		sets = append(sets, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *req.Priority)
		argIdx++
	}
	if req.AssigneeID != nil {
		sets = append(sets, fmt.Sprintf("assignee_id = $%d", argIdx))
		if *req.AssigneeID == "" {
			args = append(args, nil)
		} else {
			args = append(args, *req.AssigneeID)
		}
		argIdx++
	}
	if req.DueDate != nil {
		sets = append(sets, fmt.Sprintf("due_date = $%d", argIdx))
		if *req.DueDate == "" {
			args = append(args, nil)
		} else {
			args = append(args, *req.DueDate)
		}
		argIdx++
	}

	if len(sets) == 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "no fields to update"})
	}

	sets = append(sets, "updated_at = NOW()")
	query := fmt.Sprintf(
		`UPDATE tasks SET %s WHERE id = $%d
		 RETURNING id, title, description, status, priority, project_id, assignee_id, created_by, due_date, created_at, updated_at`,
		strings.Join(sets, ", "), argIdx,
	)
	args = append(args, taskID)

	var t models.Task
	err = h.db.QueryRowContext(c.Request().Context(), query, args...).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.ProjectID, &t.AssigneeID, &t.CreatedBy, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		slog.Error("failed to update task", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("task updated", "task_id", t.ID)
	return c.JSON(http.StatusOK, t)
}

func (h *TaskHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(string)
	taskID := c.Param("id")

	var createdBy, projectID string
	err := h.db.QueryRowContext(c.Request().Context(),
		`SELECT created_by, project_id FROM tasks WHERE id = $1`, taskID,
	).Scan(&createdBy, &projectID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "not found"})
		}
		slog.Error("failed to get task", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	var ownerID string
	_ = h.db.QueryRowContext(c.Request().Context(),
		`SELECT owner_id FROM projects WHERE id = $1`, projectID,
	).Scan(&ownerID)

	if createdBy != userID && ownerID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "only the task creator or project owner can delete this task"})
	}

	_, err = h.db.ExecContext(c.Request().Context(),
		`DELETE FROM tasks WHERE id = $1`, taskID,
	)
	if err != nil {
		slog.Error("failed to delete task", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "internal server error"})
	}

	slog.Info("task deleted", "task_id", taskID, "user_id", userID)
	return c.NoContent(http.StatusNoContent)
}
