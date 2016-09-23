package model

import (
	"github.com/yezooz/null"
)

type Service struct {
	ID          int64     `json:"id,omitempty"`
	CategoryID  int64     `json:"-"`
	ShortName   string    `json:"short_name"`
	Name        string    `json:"name,omitempty"`
	Description string    `json:"description,omitempty"`
	IsVisible   bool      `json:"-"`
	CreatedAt   null.Time `json:"-"`
	UpdatedAt   null.Time `json:"-"`
}
