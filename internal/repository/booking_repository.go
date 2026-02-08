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

// Create записва новата резервация
func (r *BookingRepository) Create(b domain.Booking) (int64, error) {
	// ВНИМАНИЕ: Тук използваме 'booking_date', а не 'created_at'!
	query := `
		INSERT INTO bookings (user_id, event_id, ticket_type_id, quantity, total_price, status, booking_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	var id int64
	// Подаваме времето сега (time.Now()) за booking_date
	err := r.DB.QueryRow(query,
		b.UserID,
		b.EventID,
		b.TicketTypeID,
		b.Quantity,
		b.TotalPrice,
		b.Status,
		time.Now(), // Това отива в booking_date
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("error creating booking: %w", err)
	}
	return id, nil
}

// ListByUser връща билетите на конкретен потребител
func (r *BookingRepository) ListByUser(userID int64) ([]domain.Booking, error) {
	// Тук правим JOIN, за да вземем и заглавието/снимката на събитието
	query := `
		SELECT 
			b.id, b.user_id, b.event_id, b.ticket_type_id, b.quantity, b.total_price, b.status, b.booking_date,
			e.title, e.image_url
		FROM bookings b
		JOIN events e ON b.event_id = e.id
		WHERE b.user_id = $1
		ORDER BY b.booking_date DESC`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var b domain.Booking
		// Сканираме booking_date, а не created_at
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.EventID, &b.TicketTypeID, &b.Quantity, &b.TotalPrice, &b.Status, &b.BookingDate,
			&b.EventTitle, &b.EventImage,
		); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	return bookings, nil
}
