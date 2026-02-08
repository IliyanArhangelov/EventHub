package domain

import "time"

type Booking struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"user_id"`
	EventID      int64   `json:"event_id"`
	TicketTypeID int64   `json:"ticket_type_id"` // Важно поле!
	Quantity     int     `json:"quantity"`
	TotalPrice   float64 `json:"total_price"`

	// Тук променяме името, за да съвпада с базата (booking_date)
	BookingDate time.Time `json:"booking_date"`

	Status string `json:"status"`

	// Тези полета са само за удобство при четене (JOIN), не се записват директно в bookings таблицата
	EventTitle string `json:"event_title,omitempty"`
	EventImage string `json:"event_image,omitempty"`
}

type CreateBookingRequest struct {
	EventID      int64 `json:"event_id"`
	TicketTypeID int64 `json:"ticket_type_id"`
	Quantity     int   `json:"quantity"`
}
