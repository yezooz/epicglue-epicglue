package manager

import (
	"gitlab.com/epicglue/epicglue/app/model"
)

type ChannelId int64

type Channel interface {
	ById(ChannelId) (*model.Channel, error)
	All() ([]model.Channel, error)

	Create(groupName string, name string, description *string) (*model.Channel, error)
	Update(channelId ChannelId, groupName string, name string, description *string) (*model.Channel, error)
	Delete(ChannelId) error
}
