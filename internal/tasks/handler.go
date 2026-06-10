package tasks

import (
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

type createRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

// Create a new task for the authenticated user.
//
//	@Summary		Create task
//	@Description	Create a new task. Requires Bearer token.
//	@Tags			tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createRequest	true	"Task details"
//	@Success		201		{object}	models.Task
//	@Failure		400		{object}	fiber.Map
//	@Failure		401		{object}	fiber.Map
//	@Router			/api/tasks [post]
func (h *Handler) Create(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req createRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title is required"})
	}

	task, err := h.service.CreateTask(userID, req.Title, req.Description)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.Status(fiber.StatusCreated).JSON(task)
}

// List returns all tasks for the authenticated user.
//
//	@Summary		List tasks
//	@Description	Get all tasks belonging to the authenticated user.
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{array}		models.Task
//	@Failure		401	{object}	fiber.Map
//	@Router			/api/tasks [get]
func (h *Handler) List(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	tasks, err := h.service.ListTasks(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.JSON(tasks)
}

// Update a task. Only the owner can update.
//
//	@Summary		Update task
//	@Description	Update title, description or status of a task. Only the task owner may update.
//	@Tags			tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string			true	"Task ID"
//	@Param			body	body		updateRequest	true	"Fields to update"
//	@Success		200		{object}	models.Task
//	@Failure		400		{object}	fiber.Map
//	@Failure		401		{object}	fiber.Map
//	@Failure		403		{object}	fiber.Map
//	@Failure		404		{object}	fiber.Map
//	@Router			/api/tasks/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var req updateRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	task, err := h.service.UpdateTask(userID, taskID, req)
	if err != nil {
		if err == ErrTaskNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "task not found"})
		}
		if err == ErrForbidden {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(task)
}

// Delete a task. Only the owner can delete.
//
//	@Summary		Delete task
//	@Description	Delete a task by ID. Only the task owner may delete.
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path	string	true	"Task ID"
//	@Success		204	"No content"
//	@Failure		401	{object}	fiber.Map
//	@Failure		403	{object}	fiber.Map
//	@Failure		404	{object}	fiber.Map
//	@Router			/api/tasks/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	err := h.service.DeleteTask(userID, taskID)
	if err != nil {
		if err == ErrTaskNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "task not found"})
		}
		if err == ErrForbidden {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
