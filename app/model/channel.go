package model

import (
	"github.com/yezooz/null"
	"time"
)

// Channel is a item storage. Items can be added automatically but running defined CLIs
// but could also be populated by customer or 3rd party via the API
//
// If Cmd is null, channel is not populated automatically
// If User is null, channel is public
//
// ServiceProfile is optional for auto-populated channels, where client's token is needed

type ChannelID int64

type Channel struct {
	ID               ChannelID   `json:"id" gorethink:"id,omitempty"`
	UserID           null.Int    `json:"-" gorethink:"user_id,reference" gorethink_ref:"id"`
	ServiceProfileID null.Int    `json:"-" gorethink:"service_profile_id,reference" gorethink_ref:"id"`
	Cmd              null.String `json:"-"`
	GroupName        string      `json:"group_name"`
	Name             string      `json:"name"`
	Description      null.String `json:"description,omitempty"`
	IsActive         bool        `json:"-"`
	IsHidden         bool        `json:"-"`
	MinRefresh       int         `json:"-"`
	CreatedAt        time.Time   `json:"-"`
	UpdatedAt        null.Time   `json:"-"`
}
