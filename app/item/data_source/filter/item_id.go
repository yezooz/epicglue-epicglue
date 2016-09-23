package filter

import (
	"fmt"
	"gitlab.com/epicglue/api/helpers"
	"gitlab.com/epicglue/api/model"
)

type ItemIdFilter struct {
	Ids []*model.Item
}

func (f *ItemIdFilter) BuildFilter() string {
	list := []string{}
	for _, item := range f.Ids {
		list = append(list, item.Id)
	}

	if len(list) == 0 {
		return ""
	}

	return fmt.Sprintf(`{"ids":{"values":%s}}`, helpers.FlattenArrayOfStrings(list))
}
