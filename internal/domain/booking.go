package domain

import "time"

type Booking struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	EventID        int64     `json:"event_id"`
	TicketTypeID   int64     `json:"ticket_type_id"`
	Quantity       int       `json:"quantity"`
	TotalPrice     float64   `json:"total_price"`
	BookingDate    time.Time `json:"booking_date"`
	Status         string    `json:"status"`
	EventTitle     string    `json:"event_title,omitempty"`
	EventImage     string    `json:"event_image,omitempty"`
	TicketTypeName string    `json:"ticket_type_name,omitempty"`
	UserEmail      string    `json:"user_email,omitempty"`
}

type CreateBookingRequest struct {
	EventID      int64 `json:"event_id"`
	TicketTypeID int64 `json:"ticket_type_id"`
	Quantity     int   `json:"quantity"`
}

type Attendee struct {
	UserEmail  string  `json:"email"`
	TicketName string  `json:"ticket_name"`
	Quantity   int     `json:"quantity"`
	TotalPrice float64 `json:"total_price"`
}
