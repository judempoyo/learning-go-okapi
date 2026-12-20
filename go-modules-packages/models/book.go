package models

import (
	"errors"
	"fmt"

	"github.com/judempoyo/learning-go-okapi/go-modules-packages/domain"
)

type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title" maxLength:"50" minLength:"5" required:"true" description:"Book name"`
	Price int    `json:"price" min:"1" max:"100" required:"true" description:"Book price"`
}

type BookRequest struct {
	Title string `json:"title" example:"Learn Okapi framework" description:"Book title"`
	Price int    `json:"price" description:"Book price" required:"true"`
}

type GetBookRequest struct {
	Title string `json:"title" required:"true"`
}

type Response struct {
	Success bool   `json:"success"`
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type ErrorResponse struct {
	Success bool `json:"success"`
	Status  int  `json:"status"`
	Message any  `json:"details"`
	Data    any  `json:"data"`
}

type BookStore struct {
	books []Book
}

func NewBookStore() *BookStore {
	return &BookStore{
		books: []Book{
			{ID: 1, Title: "Go tour", Price: 100},
			{ID: 2, Title: "Miabi", Price: 50},
			{ID: 3, Title: "Learn okapi", Price: 12},
		},
	}
}
func (bs *BookStore) generateId() int {
	lastId := bs.lastId()

	if lastId == -1 {
		return 1
	}
	return lastId + 1
}

func (bs *BookStore) lastId() int {
	if len(bs.books) == 0 {
		return -1
	}
	return bs.books[len(bs.books)-1].ID
}

func (bs *BookStore) FindAll() []Book {
	books := make([]Book, len(bs.books))
	copy(books, bs.books)

	return books
}

func (bs *BookStore) Find(id int) (Book, error) {
	for _, b := range bs.books {
		if b.ID == id {
			return b, nil
		}
	}

	return Book{}, domain.ErrBookNotFound
}

func (bs *BookStore) FindByTitle(title string) (Book, error) {
	for _, b := range bs.books {
		if b.Title == title {
			return b, nil
		}
	}

	return Book{}, domain.ErrBookNotFound
}
func (bs *BookStore) Create(b Book) (Book, error) {

	_, err := bs.FindByTitle(b.Title)
	if err == nil {
		return Book{}, domain.ErrBookAlreadyExists
	}
	if !errors.Is(err, domain.ErrBookNotFound) {
		return Book{}, err
	}

	var validationErrors []domain.ValidationError

	if b.Price <= 0 {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "price",
			Message: "must be greater than zero",
		})
	}

	if b.Title == "" {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "title",
			Message: "is required",
		})
	}

	if b.Title != "" && len(b.Title) < 3 {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "title",
			Message: fmt.Sprintf("length %v must be at least 3 characters", len(b.Title)),
		})
	}

	if len(validationErrors) > 0 {
		return Book{}, &domain.ValidationErrors{
			Errors: validationErrors,
		}
	}

	b.ID = bs.generateId()
	bs.books = append(bs.books, b)
	return b, nil
}
func (bs *BookStore) Delete(id int) error {
	for i, b := range bs.books {
		if b.ID == id {
			bs.books = append(bs.books[:i], bs.books[i+1:]...)
			bs.lastId()
			return nil
		}
	}

	return domain.ErrBookNotFound

}
