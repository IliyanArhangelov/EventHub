package domain

import "time"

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
	Quantity     int     `json:"quantity"`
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

	TicketTypes []TicketType `json:"ticket_types"`
}

type CreateEventRequest struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	ImageURL    string       `json:"image_url"`
	Location    Location     `json:"location"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	TicketTypes []TicketType `json:"ticket_types"`
}
