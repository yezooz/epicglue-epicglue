package item_store_redis

import (
	"gitlab.com/epicglue/api/connection/key_value_store"
	"gitlab.com/epicglue/api/connection/key_value_store/redis"
	"gitlab.com/epicglue/api/helpers"
)

var log = helpers.GetLogger("redis")

type ItemStoreRedis struct {
	Connection key_value_store.KeyValueStore
}

func NewItemStoreRedis() *ItemStoreRedis {
	return &ItemStoreRedis{
		Connection: redis.NewRedis(),
	}
}
