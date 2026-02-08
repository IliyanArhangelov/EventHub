package domain

import "time"

// 1. Основни структури (DB Entities)
// Това е, което се върти в базата данни
type Location struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Capacity    int    `json:"capacity"`
	Coordinates string `json:"coordinates"`
}

type TicketType struct {
	ID           int64   `json:"id"`
	EventID      int64   `json:"event_id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	Quantity     int     `json:"quantity"` // Важно: Quantity с главна буква
	SoldQuantity int     `json:"sold_quantity"`
}

type Event struct {
	ID          int64     `json:"id"`
	OrganizerID int64     `json:"organizer_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"`
	Location    Location  `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Status      string    `json:"status"`

	// Връзка към билетите (за да ги връщаме при GET заявка)
	TicketTypes []TicketType `json:"ticket_types"`
}

// 2. DTOs (Data Transfer Objects)
// Това са структурите, които очакваме от Frontend-а (React)

// CreateEventRequest дефинира точно какво е нужно за създаване на събитие.
// Тук няма ID или Status, защото потребителят не ги задава ръчно.
type CreateEventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"`
	Location    Location  `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`

	// 👇 ТОВА Е ВАЖНОТО ПОЛЕ, УВЕРИ СЕ ЧЕ ГО ИМАШ:
	TicketTypes []TicketType `json:"ticket_types"`
}

// EventResponse (Опционално) - ако искаш да скриеш някои полета при връщане
// Засега може да ползваме main Event struct за output.
