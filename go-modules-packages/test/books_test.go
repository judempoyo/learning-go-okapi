package test

import (
	"strings"
	"testing"

	"github.com/jkaninda/okapi"
	"github.com/jkaninda/okapi/okapitest"

	"github.com/judempoyo/learning-go-okapi/go-modules-packages/handlers"
	"github.com/judempoyo/learning-go-okapi/go-modules-packages/models"
	"github.com/judempoyo/learning-go-okapi/go-modules-packages/services"
)

func initiateStore() *services.BookService {

	bookStore := models.NewBookStore()
	bookService := services.NewBookService(bookStore)

	return bookService
}

func TestGetBooksHandler(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Get("/books", handlers.GetBooksHandler(bs))

	okapitest.GET(t, server.BaseURL+"/books").
		ExpectStatusOK().
		ExpectBodyContains("Go tour")
}

func TestGetBookHandler(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Get("/books/{id:int}", handlers.GetBookHandler(bs))

	okapitest.GET(t, server.BaseURL+"/books/1").
		ExpectStatusOK().
		ExpectBodyContains("Go tour")

	okapitest.GET(t, server.BaseURL+"/books/test").
		ExpectStatusBadRequest().
		ExpectBodyContains("id must be a number")

	okapitest.GET(t, server.BaseURL+"/books/9999").
		ExpectStatusNotFound()
}

func TestCreateBookHandler(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Post("/books", handlers.CreateBookHandler(bs))

	req := models.BookRequest{
		Title: "Advanced Go Programming",
		Price: 50,
	}

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(req).
		ExpectStatusCreated().
		ExpectBodyContains("Advanced Go Programming")
}

func TestDeleteBookHandler(t *testing.T) {
	server := okapi.NewTestServer(t)

	bs := initiateStore()
	server.Delete("/books/{id:int}", handlers.DeleteBookHandler(bs))

	okapitest.DELETE(t, server.BaseURL+"/books/1").
		ExpectStatusOK().
		ExpectJSONPath("message", "Book successfully deleted")
}
func TestCreateBookHandlerNegative(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Post("/books", handlers.CreateBookHandler(bs))

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(map[string]any{"price": 50}).
		ExpectStatus(422)

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Go", Price: 50}).
		ExpectStatus(422)

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Advanced Go", Price: 0}).
		ExpectStatusBadRequest()

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Advanced Go", Price: -10}).
		ExpectStatus(422)
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "", Price: -10}).
		ExpectStatus(422)
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "", Price: 10}).
		ExpectStatus(422)
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(map[string]any{}).
		ExpectStatusBadRequest()

	okapitest.POST(t, server.BaseURL+"/books").
		Body(strings.NewReader("{invalid-json}")).
		ExpectStatusBadRequest()
}

func TestDeleteBookHandlerNegative(t *testing.T) {
	server := okapi.NewTestServer(t)

	bs := initiateStore()
	server.Delete("/books/{id:int}", handlers.DeleteBookHandler(bs))

	okapitest.DELETE(t, server.BaseURL+"/books/test").
		ExpectStatusBadRequest().
		ExpectBodyContains("id must be a number")

	okapitest.DELETE(t, server.BaseURL+"/books/9999").
		ExpectStatusNotFound()

}
