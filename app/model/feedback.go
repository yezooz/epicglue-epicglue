package model

import "time"

type Feedback struct {
	ID        int64 `json:"id" gorethink:"id,omitempty"`
	UserID    int64 `gorethink:"user_id,reference" gorethink_ref:"id"`
	Text      string
	CreatedAt time.Time `json:"created_at"`
}
