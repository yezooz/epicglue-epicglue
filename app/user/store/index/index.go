package user_store_index

import "gitlab.com/epicglue/api/model"

type UserStoreIndex interface {
	CreateIndexForUser(*model.User) error
	DeleteIndexForUser(*model.User) error

	PrepareIndexToUse(*model.User) error
}
