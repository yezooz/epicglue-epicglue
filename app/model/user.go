package model

import (
	"github.com/yezooz/null"
)

type User struct {
	ID        int64     `json:"id" gorm:"primary_key"`
	Devices   []*Device `json:"-"`
	CreatedAt null.Time `json:"-"`
	UpdatedAt null.Time `json:"-"`
}
