package services

import (
	"github.com/jkaninda/logger"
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

	b, err := bs.repo.Create(models.Book{Title: req.Title, Price: req.Price})
	if err != nil {
		logger.Error(err.Error())
		return nil, err
	}

	return &b, nil
}

func (bs *BookService) FindAllBooks() []models.Book {
	return bs.repo.FindAll()
}

func (bs *BookService) FindBook(id int) (*models.Book, error) {
	b, err := bs.repo.Find(id)
	if err != nil {
		return nil, err
	}

	return &b, nil

}

func (bs *BookService) DeleteBookWithValidation(id int) error {

	err := bs.repo.Delete(id)
	if err != nil {
		return err
	}

	return nil

}
