package model

import (
	"time"
)

type ItemRaw struct {
	ID        string     `gorethink:"id,omitempty"`
	Hash      string     `json:"hash"`
	JSON      []byte     `json:"json"`
	Text      []byte     `json:"text"`
	CreatedAt *time.Time `json:"-"`
	UpdatedAt *time.Time `json:"-"`
}
