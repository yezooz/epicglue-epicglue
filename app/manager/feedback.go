package manager

import "gitlab.com/epicglue/epicglue/app/model"

type Feedback interface {
	Create(string, *model.User) error
}
