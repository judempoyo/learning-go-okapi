package handlers

import (
	"net/http"
	"strconv"

	"github.com/jkaninda/okapi"

	"github.com/judempoyo/learning-go-okapi/go-modules-packages/models"
	"github.com/judempoyo/learning-go-okapi/go-modules-packages/services"
)

func GetBooksHandler(bs *services.BookService) func(*okapi.Context) error {
	return func(c *okapi.Context) error {
		return c.OK(models.Response{
			Success: true,
			Status:  http.StatusOK,
			Message: "All books retrieved successfully",
			Data:    bs.FindAllBooks(),
		})
	}
}
func GetBookHandler(bs *services.BookService) func(*okapi.Context) error {
	return func(c *okapi.Context) error {

		bookId, err := strconv.Atoi(c.Param("id"))

		if err != nil {
			return c.ErrorBadRequest(models.ErrorResponse{
				Success: false,
				Status:  http.StatusBadRequest,
				Message: "id must be a number",
				Data:    nil,
			})
		}

		b, err := bs.FindBook(bookId)

		if err != nil {
			return c.ErrorNotFound(models.ErrorResponse{
				Success: false,
				Status:  http.StatusNotFound,
				Message: err.Error(),
				Data:    nil,
			})
		}

		response := models.Response{
			Success: true,
			Status:  http.StatusOK,
			Message: "Book retrieved successfully",
			Data:    b,
		}
		return c.OK(response)
	}
}
func DeleteBookHandler(bs *services.BookService) func(*okapi.Context) error {
	return func(c *okapi.Context) error {

		bookId, err := strconv.Atoi(c.Param("id"))

		if err != nil {
			return c.ErrorBadRequest(models.ErrorResponse{
				Success: false,
				Status:  http.StatusBadRequest,
				Message: "id must be a number",
				Data:    nil,
			})
		}
		err = bs.DeleteBookWithValidation(bookId)

		if err != nil {
			return c.ErrorNotFound(models.ErrorResponse{
				Success: false,
				Status:  http.StatusNotFound,
				Message: err.Error(),
				Data:    nil,
			})
		}

		response := models.Response{
			Success: true,
			Status:  http.StatusOK,
			Message: "Book successfully deleted",
			Data:    nil,
		}
		return c.OK(response)
	}
}
func CreateBookHandler(bs *services.BookService) func(*okapi.Context) error {
	return func(c *okapi.Context) error {
		var req models.BookRequest
		if err := c.Bind(&req); err != nil {
			return c.ErrorBadRequest(models.ErrorResponse{
				Success: false,
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				Data:    nil,
			})
		}

		book, err := bs.AddBookWithValidation(&req)
		if err != nil {
			return c.ErrorConflict(models.ErrorResponse{
				Success: false,
				Status:  http.StatusConflict,
				Message: err.Error(),
				Data:    nil,
			})
		}

		if book != nil {
			response := models.Response{
			Success: true,
			Status:  http.StatusCreated,
			Message: "Book created successfully",
			Data:    book,
		}
		return c.Created(response)
		}
		return c.ErrorInternalServerError(models.ErrorResponse{
				Success: false,
				Status:  http.StatusInternalServerError,
				Message: "Internal server error",
				Data:    nil,
			})

		
	}
}
