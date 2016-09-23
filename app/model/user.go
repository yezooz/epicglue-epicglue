package model

import (
	"time"
)

type User struct {
	ID        int64      `json:"id"`
	Devices   []*Device  `json:"-"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt *time.Time `json:"-"`
}
