package user_store_postgres

import (
	"github.com/jinzhu/gorm"
	"gitlab.com/epicglue/api/connection/database/postgres"
	"gitlab.com/epicglue/api/helpers"
)

var log = helpers.GetLogger("user")

type UserStorePostgres struct {
	Connection *gorm.DB
}

func NewUserStorePostgres() *UserStorePostgres {
	return &UserStorePostgres{
		Connection: postgres.NewPostgres(),
	}
}
