package user_store_redis

import "gitlab.com/epicglue/api/model"

func (cache UserStoreRedis) CleanupAfterUser(*model.User) error {
	return nil
}
