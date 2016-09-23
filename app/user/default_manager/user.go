package user_manager

import (
	"gitlab.com/epicglue/api/model"
)

func (m *DefaultUserManager) GetUser() *model.User {
	return m.user
}

func (m *DefaultUserManager) SetUser(user *model.User) {
	m.user = user
}
