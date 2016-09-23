package model

import (
	"crypto/sha256"
	"fmt"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"gitlab.com/epicglue/epicglue/app/helpers"
	"time"
)

var log = helpers.GetLogger("model")

type Item struct {
	ID          string `json:"id" gorethink:"id,omitempty"`
	ItemContent `json:"content"`
	ItemType    string    `json:"item_type"`
	MediaType   string    `json:"media_type"`
	Service     string    `json:"service"`
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty"`
	Author      string    `json:"author"`
	AuthorMedia *Media    `json:"author_media"`
	Media       []*Media  `json:"media,omitempty"`
	Location    *Location `json:"location,omitempty"`
	Links       `json:"links"`
	Tags        []string   `json:"tags,omitempty"`
	Visibility  string     `json:"-"`
	Points      *int64     `json:"point,omitempty"`
	Comments    *int64     `json:"comments,omitempty"`
	IsRead      bool       `json:"is_read"`
	IsGlued     bool       `json:"is_glued"`
	Channels    []int64    `json:"channels,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	IndexedAt   time.Time  `json:"indexed_at"`
}

func (i *Item) buildHash() string {
	content_id := i.ItemContent.ID
	if i.ItemContent.SecondaryID != nil {
		content_id = *i.ItemContent.SecondaryID
	}

	hasher := sha256.New()
	hasher.Write([]byte(i.Service))
	hasher.Write([]byte(content_id))

	return fmt.Sprintf("%x", hasher.Sum(nil))
}
