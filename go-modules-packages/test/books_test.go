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
	return services.NewBookService(bookStore)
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
		ExpectStatusNotFound().
		ExpectBodyContains("Book not found")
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

	// Keep the initial number of books to verify that invalid
	// requests do not modify the store.
	initialCount := len(bs.FindAllBooks())

	// Missing title.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(map[string]any{"price": 50}).
		ExpectStatus(422)

	// Duplicate title.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Miabi", Price: 50}).
		ExpectStatusConflict().
		ExpectBodyContains("Similar Book already exist")

	// Title too short.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Go", Price: 50}).
		ExpectStatus(422).
		ExpectBodyContains("title")

	// Invalid price.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Advanced Go", Price: 0}).
		ExpectStatus(422)

	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "Advanced Go", Price: -10}).
		ExpectStatus(422).
		ExpectBodyContains("price")

	// Multiple validation errors in one request.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "", Price: -10}).
		ExpectStatus(422).
		ExpectBodyContains("title").
		ExpectBodyContains("price")

	// Empty title.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(models.BookRequest{Title: "", Price: 10}).
		ExpectStatus(422).
		ExpectBodyContains("title")

	// Empty request.
	okapitest.POST(t, server.BaseURL+"/books").
		JSONBody(map[string]any{}).
		ExpectStatus(422)

	// Invalid JSON.
	okapitest.POST(t, server.BaseURL+"/books").
		Body(strings.NewReader("{invalid-json}")).
		Header("Content-Type", "application/json").
		ExpectStatusBadRequest()

	// No invalid request should have created a book.
	if got := len(bs.FindAllBooks()); got != initialCount {
		t.Errorf("expected book count to remain %d, got %d", initialCount, got)
	}
}

func TestDeleteBookHandlerNegative(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Delete("/books/{id:int}", handlers.DeleteBookHandler(bs))

	okapitest.DELETE(t, server.BaseURL+"/books/test").
		ExpectStatusBadRequest().
		ExpectBodyContains("id must be a number")

	okapitest.DELETE(t, server.BaseURL+"/books/9999").
		ExpectStatusNotFound().
		ExpectBodyContains("Book not found")
}


func TestCreateBookHandlerTitleLengthBoundaries(t *testing.T) {
	server := okapi.NewTestServer(t)
	bs := initiateStore()

	server.Post("/books", handlers.CreateBookHandler(bs))

	tests := []struct {
		name       string
		title      string
		wantStatus int
	}{
		{
			name:       "minimum title length",
			title:      "Go!",
			wantStatus: 201,
		},
		{
			name:       "maximum title length",
			title:      strings.Repeat("a", 50),
			wantStatus: 201,
		},
		{
			name:       "title exceeds maximum length",
			title:      strings.Repeat("a", 51),
			wantStatus: 422,
		},
		{
			name:       "unicode title with 50 runes",
			title:      strings.Repeat("猫", 50),
			wantStatus: 201,
		},
		{
			name:       "unicode title with 51 runes",
			title:      strings.Repeat("猫", 51),
			wantStatus: 422,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			okapitest.POST(t, server.BaseURL+"/books").
				JSONBody(models.BookRequest{
					Title: tt.title,
					Price: 50,
				}).
				ExpectStatus(tt.wantStatus)
		})
	}
}
