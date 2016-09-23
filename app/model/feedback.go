package model

import "time"

type FeedbackID int64

type Feedback struct {
	ID        FeedbackID `json:"id"`
	UserID    UserID
	Text      string
	CreatedAt time.Time `json:"created_at"`
}
