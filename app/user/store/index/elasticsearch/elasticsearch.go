package user_store_elasticsearch

import (
	"gitlab.com/epicglue/api/connection/index"
	"gitlab.com/epicglue/api/connection/index/elasticsearch"
	"gitlab.com/epicglue/api/helpers"
)

var log = helpers.GetLogger("user")

type UserStoreElasticsearch struct {
	Connection index.Index
}

func NewUserStoreElasticsearch() *UserStoreElasticsearch {
	return &UserStoreElasticsearch{
		Connection: elasticsearch.NewElasticsearch(),
	}
}
