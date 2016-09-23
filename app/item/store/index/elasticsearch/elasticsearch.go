package item_store_elasticsearch

import (
	"gitlab.com/epicglue/api/config"
	"gitlab.com/epicglue/api/connection/index"
	"gitlab.com/epicglue/api/connection/index/elasticsearch"
	"gitlab.com/epicglue/api/helpers"
	"gitlab.com/epicglue/api/item/data_source"
	"gitlab.com/epicglue/api/model"
)

var log = helpers.GetLogger("item")

type ItemStoreElasticsearch struct {
	connection index.Index
	countLimit int64
}

func NewItemStoreElasticsearch() *ItemStoreElasticsearch {
	config := config.LoadConfig()

	return &ItemStoreElasticsearch{
		connection: elasticsearch.NewElasticsearch(),
		countLimit: config.API.CountLimit,
	}
}

func (i ItemStoreElasticsearch) ProcessAllItems(user *model.User, dataSource *data_source.DataSource, fn func(*model.Items)) error {
	if err := i.connection.ScanAll(user.IndexName(), dataSource.BuildSearchQuery(), fn); err != nil {
		return err
	}

	log.Debugf("Process items for query: %s", dataSource.BuildSearchQuery())

	return nil
}
