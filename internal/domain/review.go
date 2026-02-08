package domain

import "time"

type Review struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	EventID   int64     `json:"event_id"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`

	UserEmail string `json:"user_email,omitempty"`
}

type CreateReviewRequest struct {
	TargetID int64  `json:"target_id"`
	Rating   int    `json:"rating"`
	Comment  string `json:"comment"`
}
