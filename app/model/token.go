package model

import (
	"time"
)

type Token struct {
	Service      *Service
	Identifier   string
	FriendlyName *string
	Token        string
	TokenSecret  *string
	RefreshToken *string
	Expiry       *time.Time
	Scope        *string
}
