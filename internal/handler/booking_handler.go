package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type BookingHandler struct {
	Repo *repository.BookingRepository
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)

	var req domain.BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	id, err := h.Repo.CreateBooking(userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"msg": "Booking success", "id": id})
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)
	list, err := h.Repo.GetMyBookings(userID)
	if err != nil {
		http.Error(w, "Error fetching bookings", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(list)
}
