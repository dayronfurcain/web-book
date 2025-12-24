package routes

import (
	"webook/internal/handlers"
	"webook/internal/repositories"
	"webook/internal/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupBookRoutes(app *fiber.App, db *gorm.DB) {
	movieRepo := repositories.NewBookRepositoryImpl(db)
	movieServ := services.NewBookServiceImpl(movieRepo)
	movieHandler := handlers.NewBookHandler(movieServ)

	app.Get("/", movieHandler.GetAllBooks)
	app.Get("/:id", movieHandler.GetBookById)
	app.Post("/", movieHandler.CreateBook)
	app.Patch("/:id", movieHandler.UpdateBook)
	app.Delete("/:id", movieHandler.DeleteBook)
}
