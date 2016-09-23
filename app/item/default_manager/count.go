package item_manager

import (
	"github.com/Sirupsen/logrus"
	"github.com/imdario/mergo"
	"gitlab.com/epicglue/api/item/data_source"
	"time"
)

func (m DefaultItemManager) Count(dataSource *data_source.DataSource) (int64, error) {
	startedAt := time.Now()

	count := m.getIndex().Count(m.user, dataSource)

	// ??????? TODO: remove ???????????

	logFields := logrus.Fields{
		"took":     time.Since(startedAt),
		"took_str": time.Since(startedAt).String(),
		"query":    dataSource.BuildSearchQuery(),
		"module":   "item",
		"method":   "Count",
		"result":   count,
	}
	mergo.Map(&logFields, dataSource.LogFields())
	log.WithFields(logFields).Debug("Count")

	return count, nil
}
