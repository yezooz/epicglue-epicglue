package redis

import (
	"github.com/garyburd/redigo/redis"
	"gitlab.com/epicglue/epicglue/app/connection"
	"gitlab.com/epicglue/epicglue/app/connection/key_value_store"
	"gitlab.com/epicglue/epicglue/app/helpers"
)

var log = helpers.GetLogger("redis")

type Redis struct {
	cache *connection.CacheConnection
}

func NewRedis() key_value_store.KeyValueStore {
	return &Redis{
		cache: connection.NewConnector().GetCache(),
	}
}

func (r Redis) get() redis.Conn {
	return r.cache.Get()
}

func (r Redis) release(connection redis.Conn) {
	r.cache.Release(connection)
}
