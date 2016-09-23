package model

import (
	"time"
)

type UserItem struct {
	ID        int64      `json:"id"`
	Item      *Item      `json:"item"`
	User      *User      `json:"user"`
	Channels  []int64    `json:"channels"`
	IsRead    bool       `json:"read"`
	IsGlued   bool       `json:"glued"`
	IsDeleted bool       `json:"glued"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt *time.Time `json:"-"`
}
