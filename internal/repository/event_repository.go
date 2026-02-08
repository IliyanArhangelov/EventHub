package repository

import (
	"database/sql"
	"fmt"

	"github.com/username/eventhub/internal/domain"
)

type EventRepository struct {
	DB *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{DB: db}
}

// CreateEvent записва Локация, Събитие (със снимка) и Билети в една транзакция
func (r *EventRepository) CreateEvent(e domain.Event, tickets []domain.TicketType) (int64, error) {
	// 1. Започваме транзакция (Трябва всичко да се запише или нищо)
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	// Ако нещо гръмне по средата, връщаме всичко назад
	defer tx.Rollback()

	// 2. Записваме Локацията и взимаме нейното ID
	queryLoc := `INSERT INTO locations (name, address, capacity, coordinates) 
	             VALUES ($1, $2, $3, $4) RETURNING id`

	var locationID int64
	err = tx.QueryRow(queryLoc, e.Location.Name, e.Location.Address, e.Location.Capacity, e.Location.Coordinates).Scan(&locationID)
	if err != nil {
		return 0, fmt.Errorf("failed to insert location: %w", err)
	}

	// 3. Записваме Събитието (Включително image_url)
	queryEvent := `INSERT INTO events (organizer_id, location_id, title, description, image_url, start_time, end_time, status)
	               VALUES ($1, $2, $3, $4, $5, $6, $7, 'active') RETURNING id`

	var eventID int64
	err = tx.QueryRow(queryEvent,
		e.OrganizerID,
		locationID,
		e.Title,
		e.Description,
		e.ImageURL, // <--- Тук подаваме линка към снимката
		e.StartTime,
		e.EndTime).Scan(&eventID)

	if err != nil {
		return 0, fmt.Errorf("failed to insert event: %w", err)
	}

	// 4. Записваме Типовете Билети (един по един)
	queryTicket := `INSERT INTO ticket_types (event_id, name, price, quantity, sold_quantity) 
	                VALUES ($1, $2, $3, $4, 0)`

	for _, t := range tickets {
		_, err := tx.Exec(queryTicket, eventID, t.Name, t.Price, t.Quantity)
		if err != nil {
			return 0, fmt.Errorf("failed to insert ticket type (%s): %w", t.Name, err)
		}
	}

	// 5. Потвърждаваме транзакцията (Commit)
	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return eventID, nil
}

// ListEvents връща списък с всички активни събития
func (r *EventRepository) ListEvents() ([]domain.Event, error) {
	// JOIN заявка, за да вземем данните за Event + Location
	// COALESCE(e.image_url, '') гарантира, че няма да гръмне, ако полето е NULL
	query := `
		SELECT e.id, e.organizer_id, e.title, e.description, COALESCE(e.image_url, ''), e.start_time, e.end_time, e.status,
		       l.id, l.name, l.address, l.capacity, l.coordinates
		FROM events e
		JOIN locations l ON e.location_id = l.id
		WHERE e.status = 'active'
		ORDER BY e.start_time ASC
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event

		// Сканираме данните в структурата (Внимавай с реда на полетата!)
		err := rows.Scan(
			&e.ID,
			&e.OrganizerID,
			&e.Title,
			&e.Description,
			&e.ImageURL, // <--- Сканираме снимката
			&e.StartTime,
			&e.EndTime,
			&e.Status,
			// Location fields
			&e.Location.ID,
			&e.Location.Name,
			&e.Location.Address,
			&e.Location.Capacity,
			&e.Location.Coordinates,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, nil
}
