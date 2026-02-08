package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type EventHandler struct {
	Repo *repository.EventRepository
}

// CreateEvent обработва заявката за създаване на ново събитие
func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	// 1. Взимаме ID-то на организатора от Context-а (сложено там от AuthMiddleware)
	// Това ни гарантира, че знаем кой точно създава събитието
	userID := r.Context().Value("user_id").(int64)

	// 2. Декодираме JSON заявката
	var req domain.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// 3. Преобразуваме Request обекта в Domain Event обект
	event := domain.Event{
		OrganizerID: userID, // Взимаме го от токена
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL, // <--- Тук прехвърляме линка към снимката
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Location:    req.Location, // Локацията идва като вложен обект
	}

	// 4. Записваме в базата (подаваме събитието И билетите)
	id, err := h.Repo.CreateEvent(event, req.TicketTypes)
	if err != nil {
		// В реална ситуация бихме логнали грешката, а не я връщали директно на клиента
		http.Error(w, "Failed to create event: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. Връщаме успешен отговор
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"msg": "Event created successfully",
		"id":  id,
	})
}

// ListEvents връща списък с всички активни събития (публичен достъп)
func (h *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.Repo.ListEvents()
	if err != nil {
		http.Error(w, "Server error fetching events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}
