package main

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"goSql/models"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

func AuthMiddleware(c *fiber.Ctx) error {
	tokenValue := c.Cookies("jwt")
	if tokenValue == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or invalid token"})
	}

	claims, err := VerifyToken(tokenValue) 
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token claims"})
	}

	userId, ok := claims["user_id"].(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user ID in token"})
	}
	
	intUserID := int(userId)

	exists, err := models.Users(
		qm.Where(fmt.Sprintf("%s = ?", models.UserColumns.ID), intUserID),
	).Exists(context.Background(), DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Database error: %v", err)})
	}
	
	if !exists {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "User no longer exists"})
	}

	c.Locals("userId", userId) 
	
	return c.Next()
}