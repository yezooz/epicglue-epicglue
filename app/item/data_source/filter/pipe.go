package filter

import (
	"bitbucket.org/epicglue/api/helpers"
	"bitbucket.org/epicglue/api/model"
	"fmt"
)

type PipeFilter struct {
	Pipes []*model.Pipe
}

func (f *PipeFilter) BuildFilter() string {
	list := []int64{}
	for _, p := range f.Pipes {
		list = append(list, p.Id)
	}

	if len(list) == 0 {
		return ""
	}

	if len(list) == 1 {
		return fmt.Sprintf(`{"term":{"pipes":%d}}`, list[0])
	} else {
		return fmt.Sprintf(`{"in":{"pipes":%s}}`, helpers.FlattenArrayOfInts(list))
	}
}
