package model

import (
	"time"
)

type Service struct {
	ID          int64      `json:"id,omitempty"`
	ShortName   string     `json:"short_name"`
	Name        string     `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	IsVisible   bool       `json:"-"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   *time.Time `json:"-"`
}
