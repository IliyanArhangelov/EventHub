package domain

import "time"

// 1. Дефиниция на Локация
type Location struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Capacity    int    `json:"capacity"`
	Coordinates string `json:"coordinates"` // "lat,long"
}

// 2. НОВО: Дефиниция на TicketType (това ти липсваше)
type TicketType struct {
	ID           int64   `json:"id"`
	EventID      int64   `json:"event_id"`
	Name         string  `json:"name"` // "VIP", "Regular"
	Price        float64 `json:"price"`
	Quantity     int     `json:"quantity"`      // Общ брой пуснати
	SoldQuantity int     `json:"sold_quantity"` // Колко са продадени
}

// 3. Дефиниция на Събитие
type Event struct {
	ID          int64     `json:"id"`
	OrganizerID int64     `json:"organizer_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"` // <--- НОВО ПОЛЕ
	Location    Location  `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Status      string    `json:"status"`
}

type CreateEventRequest struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	ImageURL    string       `json:"image_url"` // <--- Организаторът праща линка тук
	Location    Location     `json:"location"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	TicketTypes []TicketType `json:"ticket_types"`
}
