package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"goSql/models"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

func DownloadsHandlers(route fiber.Router) {
	route.Get("/", func(c *fiber.Ctx) error {
		userId := int(c.Locals("userId").(float64))

		books, err := models.Books(
			qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.UserID), userId),
			qm.Limit(50), 
		).All(context.Background(), DB)

		if err != nil && err != sql.ErrNoRows {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Failed to fetch download list: %v", err.Error())})
		}
		
		if len(books) == 0 {
			return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "No downloads available."})
		}

		return c.Status(fiber.StatusOK).JSON(books)
	})

	route.Get("/:bookId", func(c *fiber.Ctx) error {
		bookId, err := c.ParamsInt("bookId")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid book ID"})
		}
		
		return c.SendString(fmt.Sprintf("Serving file for book ID: %d", bookId))
	})
}