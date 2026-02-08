package repository

import (
	"database/sql"
	"fmt"

	"github.com/username/eventhub/internal/domain"
)

type BookingRepository struct {
	DB *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{DB: db}
}

func (r *BookingRepository) CreateBooking(userID int64, req domain.BookingRequest) (int64, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// 1. Проверяваме наличността и заключваме реда (FOR UPDATE)
	// Това спира други заявки да пипат този билет, докато ние не приключим
	var price float64
	var quantity, sold int

	queryCheck := `SELECT price, quantity, sold_quantity 
	               FROM ticket_types WHERE id = $1 FOR UPDATE`

	err = tx.QueryRow(queryCheck, req.TicketTypeID).Scan(&price, &quantity, &sold)
	if err != nil {
		return 0, fmt.Errorf("ticket type not found")
	}

	if (sold + req.Quantity) > quantity {
		return 0, fmt.Errorf("not enough tickets available")
	}

	// 2. Увеличаваме продадените бройки
	_, err = tx.Exec(`UPDATE ticket_types SET sold_quantity = sold_quantity + $1 WHERE id = $2`,
		req.Quantity, req.TicketTypeID)
	if err != nil {
		return 0, err
	}

	// 3. Създаваме Резервацията (Booking)
	totalPrice := price * float64(req.Quantity)
	var bookingID int64

	err = tx.QueryRow(`INSERT INTO bookings (user_id, event_id, status, total_price) 
	                   VALUES ($1, $2, 'confirmed', $3) RETURNING id`,
		userID, req.EventID, totalPrice).Scan(&bookingID)
	if err != nil {
		return 0, err
	}

	// 4. Записваме детайлите (Booking Items)
	_, err = tx.Exec(`INSERT INTO booking_items (booking_id, ticket_type_id, quantity) VALUES ($1, $2, $3)`,
		bookingID, req.TicketTypeID, req.Quantity)
	if err != nil {
		return 0, err
	}

	return bookingID, tx.Commit()
}

func (r *BookingRepository) GetMyBookings(userID int64) ([]domain.Booking, error) {
	query := `SELECT b.id, e.title, b.status, b.total_price, b.created_at 
	          FROM bookings b 
	          JOIN events e ON b.event_id = e.id 
	          WHERE b.user_id = $1`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Booking
	for rows.Next() {
		var b domain.Booking
		rows.Scan(&b.ID, &b.EventTitle, &b.Status, &b.TotalPrice, &b.CreatedAt)
		list = append(list, b)
	}
	return list, nil
}
