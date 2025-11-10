package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/pavel97go/users/internal/apperr"
	"github.com/pavel97go/users/internal/transport/http/middleware"
	"github.com/pavel97go/users/internal/usecase"
)

type UserHandler struct {
	uc usecase.UserUsecaseInterface
}

func NewUserHandler(uc usecase.UserUsecaseInterface) *UserHandler {
	return &UserHandler{uc: uc}
}

func RegisterUserRoutes(r fiber.Router, uc usecase.UserUsecaseInterface) {
	h := NewUserHandler(uc)

	users := r.Group("/users")

	users.Get("/leaderboard", h.GetLeaderboard)
	users.Get("/:id/status", h.GetStatus)
	users.Post("/:id/task/complete", h.CompleteTask)
	users.Post("/:id/referrer", h.SetReferrer)
}

// GET /users/:id/status
func (h *UserHandler) GetStatus(c *fiber.Ctx) error {
	if err := middleware.RequireSameUser(c); err != nil {
		return err
	}

	userID, err := parseIDParam(c, "id")
	if err != nil {
		return writeError(c, apperr.ErrInvalidInput)
	}

	status, err := h.uc.GetStatus(userID)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(status)
}

// GET /users/leaderboard?limit=10
func (h *UserHandler) GetLeaderboard(c *fiber.Ctx) error {
	limitStr := c.Query("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}
	if limit <= 0 {
		limit = 10
	}

	list, err := h.uc.GetLeaderboard(limit)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(list)
}

// POST /users/:id/task/complete
// body: { "task_code": "subscribe_telegram" }
func (h *UserHandler) CompleteTask(c *fiber.Ctx) error {
	if err := middleware.RequireSameUser(c); err != nil {
		return err
	}

	userID, err := parseIDParam(c, "id")
	if err != nil {
		return writeError(c, apperr.ErrInvalidInput)
	}

	var body struct {
		TaskCode string `json:"task_code"`
	}

	if err := c.BodyParser(&body); err != nil {
		return writeError(c, apperr.ErrInvalidInput)
	}
	if body.TaskCode == "" {
		return writeError(c, apperr.ErrInvalidInput)
	}

	if err := h.uc.CompleteTask(userID, body.TaskCode); err != nil {
		return writeError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
}

// POST /users/:id/referrer
// body: { "referrer_id": 123 }
func (h *UserHandler) SetReferrer(c *fiber.Ctx) error {
	if err := middleware.RequireSameUser(c); err != nil {
		return err
	}

	userID, err := parseIDParam(c, "id")
	if err != nil {
		return writeError(c, apperr.ErrInvalidInput)
	}

	var body struct {
		ReferrerID int64 `json:"referrer_id"`
	}

	if err := c.BodyParser(&body); err != nil {
		return writeError(c, apperr.ErrInvalidInput)
	}
	if body.ReferrerID <= 0 {
		return writeError(c, apperr.ErrInvalidInput)
	}

	if err := h.uc.SetReferrer(userID, body.ReferrerID); err != nil {
		return writeError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
}

func parseIDParam(c *fiber.Ctx, name string) (int64, error) {
	idStr := c.Params(name)
	if idStr == "" {
		return 0, strconv.ErrSyntax
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, strconv.ErrSyntax
	}

	return id, nil
}

func writeError(c *fiber.Ctx, err error) error {
	if err == nil {
		return nil
	}

	if ae, ok := err.(*apperr.AppError); ok {
		switch ae {
		case apperr.ErrNotFound:
			return c.Status(fiber.StatusNotFound).JSON(ae)
		case apperr.ErrUnauthorized:
			return c.Status(fiber.StatusUnauthorized).JSON(ae)
		case apperr.ErrForbidden:
			return c.Status(fiber.StatusForbidden).JSON(ae)
		case apperr.ErrInvalidInput:
			return c.Status(fiber.StatusBadRequest).JSON(ae)
		case apperr.ErrAlreadyCompleted,
			apperr.ErrAlreadyHasReferrer,
			apperr.ErrInvalidReferrer:
			return c.Status(fiber.StatusBadRequest).JSON(ae)
		default:
			return c.Status(fiber.StatusBadRequest).JSON(ae)
		}
	}
	return c.Status(fiber.StatusInternalServerError).JSON(apperr.ErrInternal)
}
