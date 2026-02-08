package domain

import "time"

type BookingRequest struct {
	EventID      int64 `json:"event_id"`
	TicketTypeID int64 `json:"ticket_type_id"`
	Quantity     int   `json:"quantity"`
}

type Booking struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	EventTitle string    `json:"event_title"`
	Status     string    `json:"status"`
	TotalPrice float64   `json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}
