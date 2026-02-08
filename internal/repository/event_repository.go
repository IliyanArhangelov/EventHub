package repository

import (
	"database/sql"
	"fmt"
	// ⚠️ ВАЖНО: Увери се, че този път съвпада с твоя go.mod
	"github.com/username/eventhub/internal/domain"
)

type EventRepository struct {
	DB *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{DB: db}
}

// CreateEvent записва събитието, локацията и билетите в една транзакция
func (r *EventRepository) CreateEvent(e domain.Event, tickets []domain.TicketType) (int64, error) {
	// 1. Започваме транзакция
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	// Ако нещо гръмне, връщаме назад (Rollback)
	defer tx.Rollback()

	// 2. Записваме Локацията
	queryLoc := `INSERT INTO locations (name, address, capacity, coordinates) 
	             VALUES ($1, $2, $3, $4) RETURNING id`
	var locationID int64
	err = tx.QueryRow(queryLoc, e.Location.Name, e.Location.Address, e.Location.Capacity, e.Location.Coordinates).Scan(&locationID)
	if err != nil {
		return 0, fmt.Errorf("failed location: %w", err)
	}

	// 3. Записваме Събитието
	queryEvent := `INSERT INTO events (organizer_id, location_id, title, description, image_url, start_time, end_time, status)
	               VALUES ($1, $2, $3, $4, $5, $6, $7, 'active') RETURNING id`
	var eventID int64
	err = tx.QueryRow(queryEvent, e.OrganizerID, locationID, e.Title, e.Description, e.ImageURL, e.StartTime, e.EndTime).Scan(&eventID)
	if err != nil {
		return 0, fmt.Errorf("failed event: %w", err)
	}

	// 4. Записваме видовете билети
	queryTicket := `INSERT INTO ticket_types (event_id, name, price, quantity, sold_quantity)
	                VALUES ($1, $2, $3, $4, 0)`
	for _, t := range tickets {
		_, err := tx.Exec(queryTicket, eventID, t.Name, t.Price, t.Quantity)
		if err != nil {
			return 0, fmt.Errorf("failed ticket: %w", err)
		}
	}

	// 5. Потвърждаваме транзакцията (Commit)
	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return eventID, nil
}

// ListActiveEvents връща списък със събития + техните билети
// Приема параметър 'search' за филтриране по заглавие или описание
func (r *EventRepository) ListActiveEvents(search string) ([]domain.Event, error) {
	// Базова заявка (COALESCE се ползва, за да не гърми, ако image_url e NULL)
	query := `
		SELECT e.id, e.organizer_id, e.title, e.description, COALESCE(e.image_url, ''), e.start_time, e.end_time, e.status,
		       l.id, l.name, l.address, l.capacity, l.coordinates
		FROM events e
		JOIN locations l ON e.location_id = l.id
		WHERE e.status = 'active'
	`

	// Динамично добавяне на търсене
	var args []interface{}
	if search != "" {
		// ILIKE е специфично за Postgres (case-insensitive)
		query += " AND (e.title ILIKE $1 OR e.description ILIKE $1)"
		args = append(args, "%"+search+"%")
	}

	query += " ORDER BY e.start_time ASC"

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event

	for rows.Next() {
		var e domain.Event
		// Сканираме данните за събитието и локацията
		err := rows.Scan(
			&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.ImageURL, &e.StartTime, &e.EndTime, &e.Status,
			&e.Location.ID, &e.Location.Name, &e.Location.Address, &e.Location.Capacity, &e.Location.Coordinates,
		)
		if err != nil {
			return nil, err
		}

		// --- ВЗИМАНЕ НА БИЛЕТИ ЗА ТОВА СЪБИТИЕ ---
		ticketRows, err := r.DB.Query(`SELECT id, event_id, name, price, quantity, sold_quantity FROM ticket_types WHERE event_id = $1`, e.ID)
		if err != nil {
			// Ако не успеем да вземем билетите, не е фатално, просто продължаваме без тях
			// или може да върнем грешка, зависи колко сме строги.
			fmt.Println("Error fetching tickets:", err)
		} else {
			defer ticketRows.Close()
			for ticketRows.Next() {
				var t domain.TicketType
				if err := ticketRows.Scan(&t.ID, &t.EventID, &t.Name, &t.Price, &t.Quantity, &t.SoldQuantity); err == nil {
					e.TicketTypes = append(e.TicketTypes, t)
				}
			}
		}
		// -----------------------------------------

		events = append(events, e)
	}

	return events, nil
}

func (r *EventRepository) GetEventByID(id int64) (*domain.Event, error) {
	query := `
		SELECT e.id, e.organizer_id, e.title, e.description, COALESCE(e.image_url, ''), e.start_time, e.end_time, e.status,
		       l.id, l.name, l.address, l.capacity, l.coordinates
		FROM events e
		JOIN locations l ON e.location_id = l.id
		WHERE e.id = $1`

	var e domain.Event
	err := r.DB.QueryRow(query, id).Scan(
		&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.ImageURL, &e.StartTime, &e.EndTime, &e.Status,
		&e.Location.ID, &e.Location.Name, &e.Location.Address, &e.Location.Capacity, &e.Location.Coordinates,
	)
	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(`SELECT id, name, price, quantity, sold_quantity FROM ticket_types WHERE event_id = $1`, e.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var t domain.TicketType
			if err := rows.Scan(&t.ID, &t.Name, &t.Price, &t.Quantity, &t.SoldQuantity); err == nil {
				e.TicketTypes = append(e.TicketTypes, t)
			}
		}
	}

	return &e, nil
}
func (r *EventRepository) ListByOrganizer(organizerID int64) ([]domain.Event, error) {
	query := `
		SELECT e.id, e.organizer_id, e.title, e.description, COALESCE(e.image_url, ''), e.start_time, e.end_time, e.status,
		       l.id, l.name, l.address, l.capacity, l.coordinates
		FROM events e
		JOIN locations l ON e.location_id = l.id
		WHERE e.organizer_id = $1
		ORDER BY e.start_time DESC
	`
	rows, err := r.DB.Query(query, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		err := rows.Scan(
			&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.ImageURL, &e.StartTime, &e.EndTime, &e.Status,
			&e.Location.ID, &e.Location.Name, &e.Location.Address, &e.Location.Capacity, &e.Location.Coordinates,
		)
		if err != nil {
			return nil, err
		}

		// Дърпаме и билетите, за да видим продажбите
		ticketRows, err := r.DB.Query(`SELECT id, name, price, quantity, sold_quantity FROM ticket_types WHERE event_id = $1`, e.ID)
		if err == nil {
			defer ticketRows.Close()
			for ticketRows.Next() {
				var t domain.TicketType
				if err := ticketRows.Scan(&t.ID, &t.Name, &t.Price, &t.Quantity, &t.SoldQuantity); err == nil {
					e.TicketTypes = append(e.TicketTypes, t)
				}
			}
		}
		events = append(events, e)
	}
	return events, nil
}

func (r *EventRepository) CancelEvent(eventID, organizerID int64) error {
	// 1. Проверяваме дали събитието съществува и дали потребителят е собственик
	var currentStatus string
	queryCheck := `SELECT status FROM events WHERE id = $1 AND organizer_id = $2`
	err := r.DB.QueryRow(queryCheck, eventID, organizerID).Scan(&currentStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("event not found or you are not the owner")
		}
		return err
	}

	if currentStatus == "cancelled" {
		return fmt.Errorf("event is already cancelled")
	}

	// 2. Обновяваме статуса
	_, err = r.DB.Exec(`UPDATE events SET status = 'cancelled' WHERE id = $1`, eventID)
	return err
}

func (r *EventRepository) UpdateEvent(e domain.Event) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryEvent := `
		UPDATE events 
		SET title=$1, description=$2, image_url=$3, start_time=$4, end_time=$5 
		WHERE id=$6 AND organizer_id=$7`

	res, err := tx.Exec(queryEvent, e.Title, e.Description, e.ImageURL, e.StartTime, e.EndTime, e.ID, e.OrganizerID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("event not found or permission denied")
	}

	queryLoc := `
		UPDATE locations 
		SET name=$1, address=$2, capacity=$3 
		WHERE id=$4`

	_, err = tx.Exec(queryLoc, e.Location.Name, e.Location.Address, e.Location.Capacity, e.Location.ID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
