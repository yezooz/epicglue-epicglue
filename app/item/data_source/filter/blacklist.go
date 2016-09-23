package filter

import (
	"fmt"
	"gitlab.com/epicglue/epicglue/app/helpers"
	"gitlab.com/epicglue/epicglue/app/model"
)

type BlacklistFilter struct {
	Ids []*model.Item
}

func (f *BlacklistFilter) BuildFilter() string {
	list := []string{}
	for _, item := range f.Ids {
		list = append(list, item.ID)
	}

	if len(list) == 0 {
		return ""
	}

	return fmt.Sprintf(`{"not":{"ids":{"values":%s}}}`, helpers.FlattenArrayOfStrings(list))
}
