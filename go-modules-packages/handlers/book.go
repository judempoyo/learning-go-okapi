package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jkaninda/okapi"

	"github.com/judempoyo/learning-go-okapi/go-modules-packages/domain"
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
			switch {
			case errors.Is(err, domain.ErrBookNotFound):
				return c.ErrorNotFound(models.ErrorResponse{
					Success: false,
					Status:  http.StatusNotFound,
					Message: "Book not found",
					Data:    nil,
				})
			default:
				return c.ErrorInternalServerError(models.ErrorResponse{
					Success: false,
					Status:  http.StatusInternalServerError,
					Message: "Internal server error",
					Data:    nil,
				})
			}
		}

		return c.OK(models.Response{
			Success: true,
			Status:  http.StatusOK,
			Message: "Book retrieved successfully",
			Data:    b,
		})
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
			switch {
			case errors.Is(err, domain.ErrBookNotFound):
				return c.ErrorNotFound(models.ErrorResponse{
					Success: false,
					Status:  http.StatusNotFound,
					Message: "Book not found",
					Data:    nil,
				})
			default:
				return c.ErrorInternalServerError(models.ErrorResponse{
					Success: false,
					Status:  http.StatusInternalServerError,
					Message: "Internal server error",
					Data:    nil,
				})
			}
		}

		return c.OK(models.Response{
			Success: true,
			Status:  http.StatusOK,
			Message: "Book successfully deleted",
			Data:    nil,
		})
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
			//var validationErr *domain.ValidationError
			var validationErrors *domain.ValidationErrors

			switch {
			case errors.Is(err, domain.ErrBookAlreadyExists):
				return c.ErrorConflict(models.ErrorResponse{
					Success: false,
					Status:  http.StatusConflict,
					Message: "Similar Book already exist, please change the title",
					Data:    nil,
				})
			case errors.As(err, &validationErrors):
				/* for _, validationErr := range validationErrors.Errors {
					fmt.Println(validationErr.Field)
					fmt.Println(validationErr.Message)
				} */
				return c.ErrorUnprocessableEntity(models.ErrorResponse{
					Success: false,
					Status:  http.StatusUnprocessableEntity,
					Message: validationErrors.Error(),
					Detail:  validationErrors.Errors,
					Data:    nil,
				})
			default:
				return c.ErrorInternalServerError(models.ErrorResponse{
					Success: false,
					Status:  http.StatusInternalServerError,
					Message: "Internal server error",
					Data:    nil,
				})
			}
		}

		return c.Created(models.Response{
			Success: true,
			Status:  http.StatusCreated,
			Message: "Book created successfully",
			Data:    book,
		})

	}
}
