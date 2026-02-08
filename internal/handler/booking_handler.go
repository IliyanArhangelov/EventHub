package handler

import (
	"encoding/json"
	"net/http"

	// ⚠️ Провери дали пътят е верен (виж go.mod)
	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type BookingHandler struct {
	Repo *repository.BookingRepository
}

// Create обработва покупката на билет
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Взимаме ID на потребителя от контекста (сложено от AuthMiddleware)
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Декодираме заявката
	var req domain.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 3. Създаваме структурата за базата данни
	// Тук обединяваме UserID от токена с данните от заявката
	booking := domain.Booking{
		UserID:       userID,
		EventID:      req.EventID,
		TicketTypeID: req.TicketTypeID,
		Quantity:     req.Quantity,
		Status:       "confirmed", // Засега директно потвърждаваме
		// TotalPrice ще се сметне или тук, или може да се подаде,
		// но за по-просто приемаме, че идва или е 0 засега.
		// В идеалния случай трябва да вземем цената от TicketType и да умножим.
		TotalPrice: 0,
	}

	// 4. Викаме Repository (ОПРАВЕНО: подаваме само 1 аргумент и взимаме 2 резултата)
	_, err := h.Repo.Create(booking)
	if err != nil {
		http.Error(w, "Failed to create booking: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"msg": "Booking successful"})
}

// List връща билетите на текущия потребител
func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ОПРАВЕНО: Функцията в репозиторито се казва ListByUser, не List
	bookings, err := h.Repo.ListByUser(userID)
	if err != nil {
		http.Error(w, "Failed to fetch bookings", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(bookings)
}
