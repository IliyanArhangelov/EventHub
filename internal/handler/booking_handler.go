package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
	"github.com/username/eventhub/internal/websocket"
)

type BookingHandler struct {
	Repo      *repository.BookingRepository
	EventRepo *repository.EventRepository
	Hub       *websocket.Hub
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req domain.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	event, err := h.EventRepo.GetEventByID(req.EventID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	var price float64
	for _, t := range event.TicketTypes {
		if t.ID == req.TicketTypeID {
			price = t.Price
			break
		}
	}

	booking := domain.Booking{
		UserID:       userID,
		EventID:      req.EventID,
		TicketTypeID: req.TicketTypeID,
		Quantity:     req.Quantity,
		Status:       "confirmed",
		TotalPrice:   price * float64(req.Quantity),
	}

	_, err = h.Repo.Create(booking)
	if err != nil {
		http.Error(w, "Failed to create booking: "+err.Error(), http.StatusInternalServerError)
		return
	}

	go h.Hub.Broadcast([]byte(`{"type":"ticket_update"}`))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"msg": "Booking successful"})
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	bookings, err := h.Repo.ListByUser(userID)
	if err != nil {
		http.Error(w, "Failed to fetch bookings", http.StatusInternalServerError)
		return
	}

	if bookings == nil {
		bookings = []domain.Booking{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := r.URL.Query().Get("id")
	bookingID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid booking ID", http.StatusBadRequest)
		return
	}

	err = h.Repo.CancelBooking(bookingID, userID)
	if err != nil {
		http.Error(w, "Failed to cancel booking: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"msg": "Booking cancelled successfully"})
}

func (h *BookingHandler) ListAttendees(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("event_id")
	eventID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	attendees, err := h.Repo.ListAttendees(eventID)
	if err != nil {
		http.Error(w, "Failed to fetch attendees", http.StatusInternalServerError)
		return
	}

	if attendees == nil {
		attendees = []domain.Attendee{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(attendees)
}

func (h *BookingHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	role, ok := r.Context().Value("role").(string)
	if !ok || role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	bookings, err := h.Repo.ListAllBookings()
	if err != nil {
		http.Error(w, "Failed to fetch all bookings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}
