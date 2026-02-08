package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type ReviewHandler struct {
	Repo *repository.ReviewRepository
}

func (h *ReviewHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req domain.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	review := domain.Review{
		UserID:  userID,
		EventID: req.TargetID,
		Rating:  req.Rating,
		Comment: req.Comment,
	}

	if err := h.Repo.Create(review); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"msg": "OK"})
}

func (h *ReviewHandler) GetEventReviews(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("event_id")
	eventID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	reviews, err := h.Repo.GetByEvent(eventID)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reviews)
}
