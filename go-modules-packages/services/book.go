package services

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/judempoyo/learning-go-okapi/go-modules-packages/domain"
	"github.com/judempoyo/learning-go-okapi/go-modules-packages/models"
)

type BookRepository interface {
	FindAll() []models.Book
	FindByTitle(title string) (models.Book, error)
	Find(id int) (models.Book, error)
	Create(book models.Book) (models.Book, error)
	Delete(id int) error
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{
		repo: repo,
	}
}

func (bs *BookService) AddBookWithValidation(req *models.BookRequest) (*models.Book, error) {
	var validationErrors []domain.ValidationError

	if req.Price <= 0 {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "price",
			Message: "must be greater than zero",
		})
	}

	if req.Title == "" {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "title",
			Message: "is required",
		})
	}

	if req.Title != "" && utf8.RuneCountInString(req.Title) < 3 {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "title",
			Message: fmt.Sprintf("length %v must be at least 3 characters", utf8.RuneCountInString(req.Title)),
		})
	}

	if req.Title != "" && utf8.RuneCountInString(req.Title) > 50 {
		validationErrors = append(validationErrors, domain.ValidationError{
			Field:   "title",
			Message: fmt.Sprintf("length %v must be at under or equal to 50 characters", utf8.RuneCountInString(req.Title)),
		})
	}

	if len(validationErrors) > 0 {
		return &models.Book{}, &domain.ValidationErrors{
			Errors: validationErrors,
		}
	}
	b, err := bs.repo.Create(models.Book{Title: req.Title, Price: req.Price})
	if err != nil {

		return nil, fmt.Errorf("create book: %w", err)
	}

	return &b, nil
}

func (bs *BookService) FindAllBooks() []models.Book {
	return bs.repo.FindAll()
}

func (bs *BookService) FindBook(id int) (*models.Book, error) {
	b, err := bs.repo.Find(id)
	if err != nil {
		if errors.Is(err, domain.ErrBookNotFound) {
			return nil, fmt.Errorf("Find book : %w ", err)
		}
		return nil, err
	}

	return &b, nil

}

func (bs *BookService) DeleteBookWithValidation(id int) error {

	err := bs.repo.Delete(id)
	if err != nil {
		if errors.Is(err, domain.ErrBookNotFound) {
			return fmt.Errorf("Delete book : %w ", err)
		}
		return err
	}

	return nil

}
