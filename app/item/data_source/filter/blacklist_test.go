package filter_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.com/epicglue/api/item/data_source/filter"
	"gitlab.com/epicglue/api/model"
	"testing"
)

func TestBlacklistFilter(t *testing.T) {
	var bf filter.BlacklistFilter
	i1 := &model.Item{
		Id: "1",
	}
	i2 := &model.Item{
		Id: "2",
	}

	bf = filter.BlacklistFilter{}
	assert.Equal(t, "", bf.BuildFilter())

	bf = filter.BlacklistFilter{
		Ids: []*model.Item{i1},
	}
	assert.Equal(t, `{"not":{"ids":{"values":["1"]}}}`, bf.BuildFilter())

	bf = filter.BlacklistFilter{
		Ids: []*model.Item{i1, i2},
	}
	assert.Equal(t, `{"not":{"ids":{"values":["1","2"]}}}`, bf.BuildFilter())
}
