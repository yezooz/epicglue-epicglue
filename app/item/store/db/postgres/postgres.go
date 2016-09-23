package item_store_postgres

import (
	"github.com/jinzhu/gorm"
	"gitlab.com/epicglue/api/connection/database/postgres"
	"gitlab.com/epicglue/api/helpers"
)

var log = helpers.GetLogger("item_store")

type ItemStorePostgres struct {
	connection *gorm.DB
}

func NewItemStorePostgres() *ItemStorePostgres {
	return &ItemStorePostgres{
		connection: postgres.NewPostgres(),
	}
}
