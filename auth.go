package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"

	"goSql/models"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

func AuthHandlers(route fiber.Router) {
	route.Post("/register", func(c *fiber.Ctx) error {
		user := &models.User{
			Username: c.FormValue("username"),
		}
		rawPassword := c.FormValue("password")

		if user.Username == "" || rawPassword == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Username and Password required",
			})
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
		}

		user.Password = string(hashed)

		err = user.Insert(context.Background(), DB, boil.Infer())
		if err != nil {
			if err.Error() == `pq: duplicate key value violates unique constraint "users_username_key"` {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Username already taken"})
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Registration failed: %v", err.Error())})
		}

		token, err := GenerateToken(user)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
		}

		c.Cookie(&fiber.Cookie{
			Name:     "jwt",
			Value:    token,
			HTTPOnly: !c.IsFromLocal(),
			Secure:   !c.IsFromLocal(),
			MaxAge:   3600 * 24 * 7,
		})

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"token": token})
	})

	route.Post("/login", func(c *fiber.Ctx) error {
		authUser := &models.User{
			Username: c.FormValue("username"),
		}
		rawPassword := c.FormValue("password")

		if authUser.Username == "" || rawPassword == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Username and Password required"})
		}

		dbUser, err := models.Users(
			qm.Where(fmt.Sprintf("%s = ?", models.UserColumns.Username), authUser.Username),
		).One(context.Background(), DB)

		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(rawPassword)); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
		}

		token, err := GenerateToken(dbUser)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
		}

		c.Cookie(&fiber.Cookie{
			Name:     "jwt",
			Value:    token,
			HTTPOnly: !c.IsFromLocal(),
			Secure:   !c.IsFromLocal(),
			MaxAge:   3600 * 24 * 7,
		})

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"token": token})

	})
}