package domain

import "time"

type EventReview struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	EventID   int64     `json:"event_id"`
	Rating    int       `json:"rating"` // 1-5
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

type OrganizerReview struct {
	ID          int64     `json:"id"`
	ReviewerID  int64     `json:"reviewer_id"`
	OrganizerID int64     `json:"organizer_id"`
	Rating      int       `json:"rating"`
	Comment     string    `json:"comment"`
	CreatedAt   time.Time `json:"created_at"`
}

type ReviewRequest struct {
	TargetID int64  `json:"target_id"` // EventID или OrganizerID
	Rating   int    `json:"rating"`
	Comment  string `json:"comment"`
}
