package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type ReviewHandler struct {
	Repo *repository.ReviewRepository
}

func (h *ReviewHandler) ReviewEvent(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)

	var req domain.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	id, err := h.Repo.CreateEventReview(userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 Bad Request
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"msg": "Review added", "id": id})
}

func (h *ReviewHandler) ReviewOrganizer(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)

	var req domain.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	id, err := h.Repo.CreateOrganizerReview(userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"msg": "Organizer reviewed", "id": id})
}
