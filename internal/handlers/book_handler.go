package handlers

import (
	"webook/internal/models"
	"webook/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type BookHandler struct {
	bookServ services.BookService
	validate *validator.Validate
}

func NewBookHandler(bookServ services.BookService) *BookHandler {
	return &BookHandler{bookServ: bookServ, validate: validator.New()}
}

func (h *BookHandler) CreateBook(c *fiber.Ctx) error {

	bookRequest := new(models.CreateBookRequest)

	if err := c.BodyParser(bookRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid data", "error": err.Error()})
	}

	if err := h.validate.Struct(bookRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid data", "error": err.Error()})
	}

	book, err := h.bookServ.CreateBook(bookRequest)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Server error", "error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Data inserted", "data": book})
}

func (h *BookHandler) DeleteBook(c *fiber.Ctx) error {

	idUUID, err := uuid.Parse(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Error ID", "error": err.Error()})
	}

	err = h.bookServ.DeleteBook(idUUID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Data not eliminated", "error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data eliminated"})
}

func (h *BookHandler) GetAllBooks(c *fiber.Ctx) error {

	books, err := h.bookServ.GetAllBooks()

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Datas not found", "error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Datas found", "data": books})
}

func (h *BookHandler) GetBookById(c *fiber.Ctx) error {
	idUUID, err := uuid.Parse(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Error ID", "error": err.Error()})
	}

	book, err := h.bookServ.GetBookById(idUUID)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Data not found", "error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data found", "data": book})
}

func (h *BookHandler) UpdateBook(c *fiber.Ctx) error {
	idUUID, err := uuid.Parse(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Error ID", "error": err.Error()})
	}

	bookRequest := new(models.UpdateBookRequest)

	if err := c.BodyParser(bookRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid data", "error": err.Error()})
	}

	if err := h.validate.Struct(bookRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid data", "error": err.Error()})
	}

	book, err := h.bookServ.UpdateBook(idUUID, bookRequest)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Data not updated", "error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data updated", "data": book})

}
