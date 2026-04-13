package middleware

import (
	"strings"

	"go-fiber-crud/internal/infrastructure"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")

	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "missing token",
		})
	}

	tokenStr := strings.Split(authHeader, " ")[1]

	token, err := infrastructure.ParseAccessToken(tokenStr)
	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid token",
		})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid token claims",
		})
	}

	userID := int(claims["user_id"].(float64))

	c.Locals("user_id", userID)

	return c.Next()
}
