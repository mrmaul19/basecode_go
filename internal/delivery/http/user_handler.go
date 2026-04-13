// internal/delivery/http/user_handler.go
package http

import (
	"go-fiber-crud/internal/domain"
	"go-fiber-crud/internal/dto"
	"go-fiber-crud/internal/infrastructure"
	"go-fiber-crud/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type UserHandler struct {
	usecase *usecase.UserUsecase
}

func NewUserHandler(u *usecase.UserUsecase) *UserHandler {
	return &UserHandler{u}
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	c.BodyParser(&req)

	user := domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	err := h.usecase.Register(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "register success",
	})
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	c.BodyParser(&req)

	user, err := h.usecase.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": err.Error()})
	}

	accessToken, _ := infrastructure.GenerateAccessToken(user.ID)
	refreshToken, _ := infrastructure.GenerateRefreshToken(user.ID)

	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func (h *UserHandler) Me(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	user, err := h.usecase.GetProfile(userID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}

	return c.JSON(fiber.Map{
		"data": user,
	})
}

func (h *UserHandler) Refresh(c *fiber.Ctx) error {
	tokenStr := c.Get("Authorization")

	token, err := infrastructure.ParseRefreshToken(tokenStr)
	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid refresh token",
		})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid token claims",
		})
	}

	userID := int(claims["user_id"].(float64))
	accessToken, _ := infrastructure.GenerateAccessToken(userID)

	return c.JSON(fiber.Map{
		"access_token": accessToken,
	})
}
