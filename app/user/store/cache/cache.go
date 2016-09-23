package user_store_cache

import "gitlab.com/epicglue/api/model"

type UserStoreCache interface {
	CreateEntriesForUser(*model.User) error
	CleanupAfterUser(*model.User) error
}
