package manager

import (
	"gitlab.com/epicglue/epicglue/app/item/data_source"
	"gitlab.com/epicglue/epicglue/app/model"
)

type Search interface {
	Search(*data_source.DataSource) ([]*model.Item, error)
}
