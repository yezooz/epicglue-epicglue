package filter_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.com/epicglue/api/item/data_source/filter"
	"gitlab.com/epicglue/api/model"
	"testing"
)

func TestFilterWithNoSubs(t *testing.T) {
	filter := filter.PipeFilter{
		Pipes: []*model.Pipe{},
	}

	assert.Equal(t, "", filter.BuildFilter())
}

func TestFilterWithSingleSub(t *testing.T) {
	subs := []*model.Pipe{
		&model.Pipe{
			Id: 1,
		},
	}

	filter := filter.PipeFilter{
		Pipes: subs,
	}

	assert.Equal(t, `{"term":{"subs":1}}`, filter.BuildFilter())
}

func TestFilterWithMultipleSubs(t *testing.T) {
	subs := []*model.Pipe{
		&model.Pipe{
			Id: 1,
		},
		&model.Pipe{
			Id: 2,
		},
		&model.Pipe{
			Id: 3,
		},
	}

	filter := filter.PipeFilter{
		Pipes: subs,
	}

	assert.Equal(t, `{"in":{"subs":[1,2,3]}}`, filter.BuildFilter())
}
