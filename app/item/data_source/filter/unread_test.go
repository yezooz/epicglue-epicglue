package filter_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.com/epicglue/api/item/data_source/filter"
	"testing"
)

func TestUnreadFilter(t *testing.T) {
	var uf filter.UnreadFilter

	uf = filter.UnreadFilter{}
	assert.Equal(t, "", uf.BuildFilter())

	uf = filter.UnreadFilter{
		OnlyUnread: true,
	}
	assert.Equal(t, `{"missing":{"field":"read"}}`, uf.BuildFilter())

	uf = filter.UnreadFilter{
		OnlyRead: true,
	}
	assert.Equal(t, `{"exists":{"field":"read"}}`, uf.BuildFilter())

	uf = filter.UnreadFilter{
		OnlyRead:   true,
		OnlyUnread: true,
	}
	assert.Equal(t, "", uf.BuildFilter())
}
