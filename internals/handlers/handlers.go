package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/config"
	"github.com/roshith/connectionPooling/internals/models"
	"github.com/roshith/connectionPooling/internals/service"
	"github.com/roshith/connectionPooling/internals/utils"
)

type UserHandler struct {
	srv     *service.UserService
	app     *config.AppConfig
	limiter *utils.LoginLimiter
}

func NewUserHandler(srv *service.UserService, app *config.AppConfig, limit *utils.LoginLimiter) *UserHandler {
	return &UserHandler{srv: srv, app: app, limiter: limit}
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	var u models.User

	if err := c.BodyParser(&u); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid request body"})
	}

	if u.Tenant == "" || u.Email == "" || u.Password == "" {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "tenant, email and password required"})
	}

	if err := h.srv.Register(&u); err != nil {
		return c.Status(fiber.StatusConflict).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).
		JSON(fiber.Map{"message": "user registered", "user": u})
}
func (h *UserHandler) Login(c *fiber.Ctx) error {

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Tenant   string `json:"tenant"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Email == "" || req.Password == "" || req.Tenant == "" {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "email password and tenant code strictly needed"})
	}

	user, err := h.srv.Login(req.Tenant, req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).
			JSON(fiber.Map{"error": err.Error()})
	}

	token, err := utils.Generate(h.app.Secret, user.ID, user.Email, req.Tenant)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "token generation failed"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "login successful",
		"token":   token,
	})
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).
			JSON(fiber.Map{"error": "tenant missing"})
	}

	id, ok := c.Locals("id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).
			JSON(fiber.Map{"error": "user id missing"})
	}

	user, err := h.srv.GetProfile(tenant, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"user": user})
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "tenant missing"})
	}

	id, ok := c.Locals("id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user id missing"})
	}

	var body struct {
		Name     string
		Email    string
		Password string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid body"})
	}

	if err := h.srv.UpdateProfile(tenant, id, body.Name, body.Email, body.Password); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "profile updated"})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "tenant missing"})
	}

	id, convErr := strconv.Atoi(c.Params("id"))
	if convErr != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid id"})
	}

	if err := h.srv.DeleteUser(tenant, uint(id)); err != nil {
		return c.Status(fiber.StatusNotFound).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "user deleted"})
}

func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "tenant missing"})
	}

	users, err := h.srv.AllUsers(tenant)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"users": users})
}
func (h *UserHandler) GetLogerForSpecificUser(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "tenant missing"})
	}

	email, _ := c.Locals("email").(string)

	logs, err := h.srv.GetLogerDetails(tenant, email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"logs": logs})
}

func (h *UserHandler) GetAllLogs(c *fiber.Ctx) error {
	tenant, ok := c.Locals("tenant").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "tenant missing"})
	}
	logs, err := h.srv.GetAlllogs(tenant)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"logs": logs})
}
