package manager

import "gitlab.com/epicglue/epicglue/app/model"

type ItemId string

type Item interface {
	Add(*model.Item) (*model.Item, error)
	Update(ItemId, *model.Item) (*model.Item, error)
	Delete(ItemId) error
}
