package manager

import (
	"github.com/dogenzaka/go-iap/appstore"
	"gitlab.com/epicglue/epicglue/app/model"
)

type Payment interface {
	Plans() []*model.Plan
	Pay(*model.Plan, *appstore.IAPRequest) error
}
