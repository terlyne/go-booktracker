package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/services"
	"github.com/terlyne/go-booktracker/internal/transport/rest/dto"
)

type BookHandler struct {
	service *services.BookService
}

func InitBookHandler(db database.Database) *BookHandler {
	bookService := services.InitBookService(db)
	return &BookHandler{
		service: bookService,
	}
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateBookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// parsing date
	publishedAt, err := time.Parse("2006-01-02", req.PublishedAt)
	if err != nil {
		http.Error(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	// parsing publisher id
	publisherID, err := uuid.Parse(req.PublisherID)
	if err != nil {
		http.Error(w, "Invalid publisher id", http.StatusBadRequest)
		return
	}

	book, err := h.service.CreateBook(req.Title, publishedAt, publisherID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// giving back json
	bookResponse := dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		PublishedAt: book.PublishedAt,
		PublisherID: book.PublisherID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bookResponse)
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	bookIDStr := chi.URLParam(r, "id")
	if bookIDStr == "" {
		http.Error(w, "Invalid parameter", http.StatusBadRequest)
		return
	}

	bookID, err := uuid.Parse(bookIDStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	book, err := h.service.GetBookByID(bookID)
	if err != nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	bookResponse := dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		PublishedAt: book.PublishedAt,
		PublisherID: book.PublisherID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookResponse)
}
