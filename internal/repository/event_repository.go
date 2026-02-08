package repository

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/username/eventhub/internal/domain"
)

type EventRepository struct {
	DB *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{DB: db}
}

// CreateEvent записва събитието И билетите
func (r *EventRepository) CreateEvent(e domain.Event, tickets []domain.TicketType) (int64, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// 1. Записваме Локацията
	queryLoc := `INSERT INTO locations (name, address, capacity, coordinates) 
	             VALUES ($1, $2, $3, $4) RETURNING id`
	var locationID int64
	err = tx.QueryRow(queryLoc, e.Location.Name, e.Location.Address, e.Location.Capacity, e.Location.Coordinates).Scan(&locationID)
	if err != nil {
		return 0, fmt.Errorf("failed location: %w", err)
	}

	// 2. Записваме Събитието
	queryEvent := `INSERT INTO events (organizer_id, location_id, title, description, image_url, start_time, end_time, status)
	               VALUES ($1, $2, $3, $4, $5, $6, $7, 'active') RETURNING id`
	var eventID int64
	err = tx.QueryRow(queryEvent, e.OrganizerID, locationID, e.Title, e.Description, e.ImageURL, e.StartTime, e.EndTime).Scan(&eventID)
	if err != nil {
		return 0, fmt.Errorf("failed event: %w", err)
	}

	// 3. Записваме Билетите (ВАЖНО: Тук взимаме t.Quantity)
	queryTicket := `INSERT INTO ticket_types (event_id, name, price, quantity, sold_quantity) 
	                VALUES ($1, $2, $3, $4, 0)`

	for _, t := range tickets {
		// Log за проверка дали Quantity се подава правилно към базата
		log.Printf("Saving Ticket: %s, Price: %f, Qty: %d", t.Name, t.Price, t.Quantity)

		_, err := tx.Exec(queryTicket, eventID, t.Name, t.Price, t.Quantity)
		if err != nil {
			return 0, fmt.Errorf("failed ticket: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return eventID, nil
}

// ListEvents връща събитията + ТЕХНИТЕ БИЛЕТИ
func (r *EventRepository) ListEvents() ([]domain.Event, error) {
	// 1. Взимаме всички събития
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

	// 2. Въртим цикъл през всяко събитие
	for rows.Next() {
		var e domain.Event
		err := rows.Scan(
			&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.ImageURL, &e.StartTime, &e.EndTime, &e.Status,
			&e.Location.ID, &e.Location.Name, &e.Location.Address, &e.Location.Capacity, &e.Location.Coordinates,
		)
		if err != nil {
			return nil, err
		}

		// --- ТУК Е МАГИЯТА, КОЯТО ЛИПСВАШЕ ---
		// 3. За всяко събитие правим бърза заявка, за да вземем билетите му
		ticketRows, err := r.DB.Query(`SELECT id, name, price, quantity, sold_quantity FROM ticket_types WHERE event_id = $1`, e.ID)
		if err != nil {
			log.Println("Error fetching tickets:", err)
			continue
		}

		var tickets []domain.TicketType
		for ticketRows.Next() {
			var t domain.TicketType
			if err := ticketRows.Scan(&t.ID, &t.Name, &t.Price, &t.Quantity, &t.SoldQuantity); err != nil {
				continue
			}
			t.EventID = e.ID
			tickets = append(tickets, t)
		}
		ticketRows.Close()

		// Залепяме намерените билети към събитието
		e.TicketTypes = tickets
		// ---------------------------------------

		events = append(events, e)
	}

	return events, nil
}
