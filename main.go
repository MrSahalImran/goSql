package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	// Removed: "github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Initialize Database Connection
	InitializeDB()
	
	// Create Fiber app
	app := fiber.New()
	// app.Use(logger.New()) // This line is now commented out/removed

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to the SQLBoiler App!")
	})

	// Setup Auth Routes (Unprotected)
	authRoute := app.Group("/auth")
	AuthHandlers(authRoute)

	// Setup API Routes (Protected)
	apiRoute := app.Group("/api")
	
	// Apply AuthMiddleware to protect API routes
	apiRoute.Use(AuthMiddleware) 
	
	// Mount Book Handlers
	BookHandlers(apiRoute.Group("/books"))
    
	// DownloadsHandlers(apiRoute.Group("/downloads"))

	log.Fatal(app.Listen(":3000"))
}