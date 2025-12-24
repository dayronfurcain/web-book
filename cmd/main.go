package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"webook/database"
	"webook/internal/routes"
)

func main() {

	db, err := database.NewDatabase()

	if err != nil {
		log.Fatalf("Failed database. Error: %v", err)
	}

	app := fiber.New()
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Server running"})
	})

	routes.SetupBookRoutes(app, db)

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "Path not found", "path": c.Path()})
	})

	log.Fatal(app.Listen(":8080"))

}
