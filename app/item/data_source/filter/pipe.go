package filter

import (
	"fmt"
	"gitlab.com/epicglue/epicglue/app/helpers"
	"gitlab.com/epicglue/epicglue/app/model"
)

type PipeFilter struct {
	Pipes []*model.Pipe
}

func (f *PipeFilter) BuildFilter() string {
	list := []int64{}
	for _, p := range f.Pipes {
		list = append(list, p.ID)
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
