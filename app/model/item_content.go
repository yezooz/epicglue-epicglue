package model

import (
	"time"
)

type ItemContent struct {
	ID          string     `json:"id"`
	OrderBy     *time.Time `json:"order_by"`
	SecondaryID *string    `json:"secondary_id,omitempty"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}
