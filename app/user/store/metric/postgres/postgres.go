package user_store_metric_postgres

import (
	"gitlab.com/epicglue/api/helpers"
	"gitlab.com/epicglue/api/metric"
)

var log = helpers.GetLogger("metric")

type UserMetricPostgres struct {
	metric metric.Metric
}

func NewUserMetricPostgres() *UserMetricPostgres {
	return &UserMetricPostgres{
		metric: nil,
	}
}
