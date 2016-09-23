package model

import (
	"github.com/yezooz/null"
	"time"
)

type ItemContent struct {
	ID          string      `json:"id"`
	OrderBy     *time.Time  `json:"order_by"`
	SecondaryID null.String `json:"secondary_id,omitempty"`
	CreatedAt   *time.Time  `json:"created_at,omitempty"`
	UpdatedAt   null.Time   `json:"updated_at,omitempty"`
}
