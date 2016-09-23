package model

import (
	"time"
)

// Channel is a item storage. Items can be added automatically but running defined CLIs
// but could also be populated by customer or 3rd party via the API
//
// If Cmd is null, channel is not populated automatically
// If User is null, channel is public
//
// ServiceProfile is optional for auto-populated channels, where client's token is needed

type Channel struct {
	ID               int64      `json:"id" gorethink:"id,omitempty"`
	UserID           *int64     `json:"-" gorethink:"user_id,reference" gorethink_ref:"id"`
	ServiceProfileID *int64     `json:"-" gorethink:"service_profile_id,reference" gorethink_ref:"id"`
	Cmd              string     `json:"-"`
	GroupName        string     `json:"group_name"`
	Name             string     `json:"name"`
	Description      *string    `json:"description,omitempty"`
	IsActive         bool       `json:"-"`
	IsHidden         bool       `json:"-"`
	MinRefresh       int        `json:"-"`
	CreatedAt        time.Time  `json:"-"`
	UpdatedAt        *time.Time `json:"-"`
}
