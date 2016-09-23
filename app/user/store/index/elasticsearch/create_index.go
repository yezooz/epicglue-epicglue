package user_store_elasticsearch

import (
	"gitlab.com/epicglue/api/connection/index/elasticsearch"
	"gitlab.com/epicglue/api/model"
)

func (inx UserStoreElasticsearch) CreateIndexForUser(user *model.User) error {
	es := elasticsearch.NewElasticsearch()
	return es.CreateIndex(user.IndexName())
}
