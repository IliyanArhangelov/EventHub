package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type EventHandler struct {
	Repo *repository.EventRepository
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	role, ok := r.Context().Value("role").(string)
	if !ok || role != "organizer" {
		http.Error(w, "Forbidden: Only organizers can create events", http.StatusForbidden)
		return
	}

	var req domain.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	event := domain.Event{
		OrganizerID: userID,
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		Location:    req.Location,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Status:      "active",
	}

	if event.StartTime.IsZero() {
		event.StartTime = time.Now()
	}
	if event.EndTime.IsZero() {
		event.EndTime = event.StartTime.Add(2 * time.Hour)
	}

	id, err := h.Repo.CreateEvent(event, req.TicketTypes)
	if err != nil {
		http.Error(w, "Failed to create event: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"msg": "Event created successfully",
		"id":  id,
	})
}

func (h *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {

	queryParam := r.URL.Query().Get("q")

	events, err := h.Repo.ListActiveEvents(queryParam)
	if err != nil {
		http.Error(w, "Failed to fetch events: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if events == nil {
		events = []domain.Event{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func (h *EventHandler) ListMyEvents(w http.ResponseWriter, r *http.Request) {

	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	role, ok := r.Context().Value("role").(string)
	if !ok || role != "organizer" {
		http.Error(w, "Forbidden: Only organizers can see this", http.StatusForbidden)
		return
	}

	events, err := h.Repo.ListByOrganizer(userID)
	if err != nil {
		http.Error(w, "Failed to fetch events: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if events == nil {
		events = []domain.Event{}
	}
	json.NewEncoder(w).Encode(events)
}

func (h *EventHandler) CancelEvent(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)
	role := r.Context().Value("role").(string)

	idStr := r.URL.Query().Get("id")
	eventID, _ := strconv.ParseInt(idStr, 10, 64)

	event, _ := h.Repo.GetEventByID(eventID)

	if role != "admin" && event.OrganizerID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err := h.Repo.CancelEvent(eventID, event.OrganizerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
func (h *EventHandler) GetAttendees(w http.ResponseWriter, r *http.Request) {

	organizerID := r.Context().Value("user_id").(int64)

	idStr := r.URL.Query().Get("id")
	eventID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	event, err := h.Repo.GetEventByID(eventID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}
	if event.OrganizerID != organizerID {
		http.Error(w, "Forbidden: You are not the organizer of this event", http.StatusForbidden)
		return
	}

}

func (h *EventHandler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	role, ok := r.Context().Value("role").(string)
	if !ok || role != "organizer" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req domain.Event
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	req.OrganizerID = userID

	if err := h.Repo.UpdateEvent(req); err != nil {
		http.Error(w, "Failed to update event: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"msg": "Event updated successfully"})
}
func (h *EventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	event, err := h.Repo.GetEventByID(id)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}
