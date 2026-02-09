package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/username/eventhub/internal/domain"
)

type BookingRepository struct {
	DB *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{DB: db}
}

func (r *BookingRepository) Create(b domain.Booking) (int64, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	queryBooking := `
		INSERT INTO bookings (user_id, event_id, ticket_type_id, quantity, total_price, status, booking_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	var id int64
	err = tx.QueryRow(queryBooking,
		b.UserID, b.EventID, b.TicketTypeID, b.Quantity, b.TotalPrice, b.Status, time.Now(),
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("error creating booking: %w", err)
	}

	queryUpdateTicket := `UPDATE ticket_types SET sold_quantity = sold_quantity + $1 WHERE id = $2`
	_, err = tx.Exec(queryUpdateTicket, b.Quantity, b.TicketTypeID)
	if err != nil {
		return 0, fmt.Errorf("error updating ticket count: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func (r *BookingRepository) ListByUser(userID int64) ([]domain.Booking, error) {
	query := `
		SELECT 
			b.id, b.user_id, b.event_id, b.ticket_type_id, b.quantity, b.total_price, b.status, b.booking_date,
			e.title, COALESCE(e.image_url, ''),
			t.name
		FROM bookings b
		JOIN events e ON b.event_id = e.id
		JOIN ticket_types t ON b.ticket_type_id = t.id
		WHERE b.user_id = $1
		ORDER BY b.booking_date DESC
	`
	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var b domain.Booking
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.EventID, &b.TicketTypeID, &b.Quantity, &b.TotalPrice, &b.Status, &b.BookingDate,
			&b.EventTitle, &b.EventImage,
			&b.TicketTypeName,
		); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	return bookings, nil
}

func (r *BookingRepository) CancelBooking(bookingID, userID int64) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var ticketTypeID int64
	var quantity int

	queryGet := `SELECT ticket_type_id, quantity FROM bookings WHERE id = $1 AND user_id = $2`
	err = tx.QueryRow(queryGet, bookingID, userID).Scan(&ticketTypeID, &quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("booking not found or not owned by user")
		}
		return err
	}

	_, err = tx.Exec(`DELETE FROM bookings WHERE id = $1`, bookingID)
	if err != nil {
		return err
	}

	queryUpdate := `UPDATE ticket_types SET sold_quantity = sold_quantity - $1 WHERE id = $2`
	_, err = tx.Exec(queryUpdate, quantity, ticketTypeID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *BookingRepository) ListAttendees(eventID int64) ([]domain.Attendee, error) {
	query := `
		SELECT u.email, t.name, b.quantity, b.total_price
		FROM bookings b
		JOIN users u ON b.user_id = u.id
		JOIN ticket_types t ON b.ticket_type_id = t.id
		WHERE b.event_id = $1 AND b.status = 'confirmed'
		ORDER BY b.booking_date DESC
	`
	rows, err := r.DB.Query(query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendees []domain.Attendee
	for rows.Next() {
		var a domain.Attendee
		if err := rows.Scan(&a.UserEmail, &a.TicketName, &a.Quantity, &a.TotalPrice); err != nil {
			return nil, err
		}
		attendees = append(attendees, a)
	}
	return attendees, nil
}

func (r *BookingRepository) ListAllBookings() ([]domain.Booking, error) {
	query := `
		SELECT 
			b.id, b.user_id, b.event_id, b.ticket_type_id, b.quantity, b.total_price, b.status, b.booking_date,
			e.title, u.email, t.name
		FROM bookings b
		JOIN events e ON b.event_id = e.id
		JOIN users u ON b.user_id = u.id
		JOIN ticket_types t ON b.ticket_type_id = t.id
		ORDER BY b.booking_date DESC
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var b domain.Booking
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.EventID, &b.TicketTypeID, &b.Quantity, &b.TotalPrice, &b.Status, &b.BookingDate,
			&b.EventTitle, &b.UserEmail, &b.TicketTypeName,
		); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}
