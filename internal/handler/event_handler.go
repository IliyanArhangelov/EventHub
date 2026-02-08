package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type EventHandler struct {
	Repo *repository.EventRepository
}

// CreateEvent обработва заявката за създаване на ново събитие
func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	// 1. Взимаме ID-то на потребителя от контекста (защита)
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Декодираме в REQUEST структурата (DTO)
	// Това ни пази от това някой да прати фалшиво ID или Status
	var req domain.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// 3. Ръчно прехвърляне (Mapping) от DTO към Domain Entity
	// Това е "досадната", но сигурна част.
	event := domain.Event{
		OrganizerID: userID, // Взимаме го от токена, не от JSON-а!
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		Location:    req.Location,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Status:      "active", // Ние определяме статуса, не потребителят
	}

	// Валидация на дати (Simple Logic)
	if event.StartTime.IsZero() {
		event.StartTime = time.Now()
	}
	if event.EndTime.IsZero() {
		event.EndTime = event.StartTime.Add(2 * time.Hour)
	}

	// 4. Запис в базата чрез Repository-то
	// Подаваме req.TicketTypes отделно, защото Repository-то ги очаква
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

// ListEvents връща списък с всички активни събития
func (h *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.Repo.ListEvents()
	if err != nil {
		http.Error(w, "Server error fetching events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// Ако няма събития, връщаме празен масив вместо null
	if events == nil {
		w.Write([]byte("[]"))
		return
	}

	json.NewEncoder(w).Encode(events)
}
