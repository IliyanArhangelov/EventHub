package repository

import (
	"database/sql"
	"fmt"

	"github.com/username/eventhub/internal/domain"
)

type ReviewRepository struct {
	DB *sql.DB
}

func NewReviewRepository(db *sql.DB) *ReviewRepository {
	return &ReviewRepository{DB: db}
}

// CreateEventReview добавя ревю за събитие
func (r *ReviewRepository) CreateEventReview(userID int64, req domain.ReviewRequest) (int64, error) {
	// 1. Проверка: Има ли потребителят потвърдена резервация за това събитие?
	var exists bool
	checkQuery := `SELECT EXISTS(
		SELECT 1 FROM bookings 
		WHERE user_id = $1 AND event_id = $2 AND status = 'confirmed'
	)`
	if err := r.DB.QueryRow(checkQuery, userID, req.TargetID).Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		return 0, fmt.Errorf("you can only review events you have attended")
	}

	// 2. Проверка: Дали вече не е писал ревю? (Unique Constraint ще хване това, но е добре да сме учтиви)

	// 3. Запис
	query := `INSERT INTO event_reviews (user_id, event_id, rating, comment)
	          VALUES ($1, $2, $3, $4) RETURNING id`

	var id int64
	err := r.DB.QueryRow(query, userID, req.TargetID, req.Rating, req.Comment).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to add review (maybe duplicate?): %w", err)
	}
	return id, nil
}

// CreateOrganizerReview добавя ревю за организатор
func (r *ReviewRepository) CreateOrganizerReview(reviewerID int64, req domain.ReviewRequest) (int64, error) {
	// 1. Проверка: Потребителят бил ли е на НЯКОЕ събитие на този организатор?
	var exists bool
	checkQuery := `SELECT EXISTS(
		SELECT 1 FROM bookings b
		JOIN events e ON b.event_id = e.id
		WHERE b.user_id = $1 AND e.organizer_id = $2 AND b.status = 'confirmed'
	)`

	if err := r.DB.QueryRow(checkQuery, reviewerID, req.TargetID).Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		return 0, fmt.Errorf("you must attend an event by this organizer to review them")
	}

	// 2. Запис
	query := `INSERT INTO organizer_reviews (reviewer_id, organizer_id, rating, comment)
	          VALUES ($1, $2, $3, $4) RETURNING id`

	var id int64
	err := r.DB.QueryRow(query, reviewerID, req.TargetID, req.Rating, req.Comment).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to add review: %w", err)
	}
	return id, nil
}
