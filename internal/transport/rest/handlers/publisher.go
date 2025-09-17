package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/services"
	"github.com/terlyne/go-booktracker/internal/transport/rest/dto"
)

type PublisherHandler struct {
	service *services.PublisherService
}

func InitPublisherHandler(db database.Database) *PublisherHandler {
	pubsliherService := services.InitPublisherService(db)
	return &PublisherHandler{
		service: pubsliherService,
	}
}

func (h *PublisherHandler) CreatePublisher(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePublisherRequest

	reqData, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Reading JSON error: "+err.Error())
	}

	if err := json.Unmarshal(reqData, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "Invalid JSON: "+err.Error())
	}

	publisher, err := h.service.CreatePublisher(req.OrgName, req.Address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	publisherResponse := dto.PublisherResponse{
		ID:      publisher.ID,
		OrgName: publisher.OrgName,
		Address: publisher.Address,
	}

	jsonResp, _ := json.Marshal(publisherResponse)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonResp)
}
