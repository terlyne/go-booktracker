package rest

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/terlyne/go-booktracker/internal/config"
	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/transport/rest/handlers"
)

type HTTPServer struct {
	Router  *chi.Mux
	Address string
	db      database.Database
}

func Init(cfg *config.Config, db database.Database) *HTTPServer {
	router := chi.NewRouter()

	server := &HTTPServer{
		Router:  router,
		db:      db,
		Address: cfg.Server.Address,
	}

	server.registerHandlers()
	return server
}

func (s *HTTPServer) registerHandlers() {
	bookHandler := handlers.InitBookHandler(s.db)
	publisherHandler := handlers.InitPublisherHandler(s.db)

	s.Router.Post("/books", bookHandler.CreateBook)
	s.Router.Get("/books/{id}", bookHandler.GetBookByID)

	s.Router.Post("/publishers", publisherHandler.CreatePublisher)
}

func (s *HTTPServer) Start() error {
	if err := http.ListenAndServe(s.Address, s.Router); err != nil {
		return fmt.Errorf("failed to start http server: %w", err)
	}
	return nil
}
