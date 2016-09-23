package item_store_metric_postgres

import (
	"gitlab.com/epicglue/api/helpers"
	"gitlab.com/epicglue/api/metric"
)

var log = helpers.GetLogger("item_metric")

type ItemMetricPostgres struct {
	metric metric.Metric
}

func NewItemMetricPostgres() *ItemMetricPostgres {
	return &ItemMetricPostgres{
		metric: nil,
	}
}
