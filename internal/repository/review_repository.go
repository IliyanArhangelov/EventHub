package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/username/eventhub/internal/domain"
)

type ReviewRepository struct {
	DB *sql.DB
}

func NewReviewRepository(db *sql.DB) *ReviewRepository {
	return &ReviewRepository{DB: db}
}

func (r *ReviewRepository) Create(review domain.Review) error {
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM reviews WHERE user_id=$1 AND event_id=$2)`
	r.DB.QueryRow(checkQuery, review.UserID, review.EventID).Scan(&exists)

	if exists {
		return fmt.Errorf("already reviewed")
	}

	query := `
		INSERT INTO reviews (user_id, event_id, rating, comment, created_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.DB.Exec(query, review.UserID, review.EventID, review.Rating, review.Comment, time.Now())
	return err
}

func (r *ReviewRepository) GetByEvent(eventID int64) ([]domain.Review, error) {
	query := `
		SELECT r.id, r.user_id, r.event_id, r.rating, COALESCE(r.comment, ''), r.created_at, u.email
		FROM reviews r
		JOIN users u ON r.user_id = u.id
		WHERE r.event_id = $1
		ORDER BY r.created_at DESC`

	rows, err := r.DB.Query(query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []domain.Review
	for rows.Next() {
		var rev domain.Review
		if err := rows.Scan(&rev.ID, &rev.UserID, &rev.EventID, &rev.Rating, &rev.Comment, &rev.CreatedAt, &rev.UserEmail); err != nil {
			return nil, err
		}
		reviews = append(reviews, rev)
	}

	if reviews == nil {
		return []domain.Review{}, nil
	}

	return reviews, nil
}
