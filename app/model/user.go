package model

import (
	"time"
)

type UserID int64

type User struct {
	ID        UserID     `json:"id" gorm:"primary_key"`
	Devices   []*Device  `json:"-"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt *time.Time `json:"-"`
}
