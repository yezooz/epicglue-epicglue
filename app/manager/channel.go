package manager

import (
	"gitlab.com/epicglue/epicglue/app/model"
)

type Channel interface {
	Get(model.ChannelID) (*model.Channel, error)
	All() ([]model.Channel, error)

	Create(model.Channel) (*model.Channel, error)
	Update(model.Channel) (*model.Channel, error)
	Delete(model.ChannelID) error
}
