package model

import "github.com/yezooz/null"

type ItemRaw struct {
	ID        string
	Hash      string    `json:"hash"`
	JSON      []byte    `json:"json"`
	Text      []byte    `json:"text"`
	CreatedAt null.Time `json:"-"`
	UpdatedAt null.Time `json:"-"`
}
