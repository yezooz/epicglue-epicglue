package manager

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/yezooz/null"
	"gitlab.com/epicglue/epicglue/app/connection/database/postgres"
	"gitlab.com/epicglue/epicglue/app/model"
)

type DefaultDataManager struct {
	db *gorm.DB
}

func NewDefaultDataManager() DataManager {
	return &DefaultDataManager{
		db: postgres.NewPostgres(),
	}
}

func (m DefaultDataManager) Channels(user *model.User) ([]model.Channel, error) {
	channels := []model.Channel{}

	var query string
	if user == nil {
		query = "user_id IS NULL AND is_active = TRUE AND is_hidden = FALSE"
	} else {
		query = "(user_id = ? OR user_id IS NULL) AND is_active = TRUE AND is_hidden = FALSE"
	}

	if db := m.db.Where(query, user.Id).Order("created_at").Find(&channels); db.Error != nil {
		return nil, db.Error
	}

	return channels, nil
}

func (m DefaultDataManager) Channel(user *model.User, channelId int64) (*model.Channel, error) {
	channel := model.Channel{}
	if db := m.db.First(&channel, channelId); db.Error != nil {
		return nil, db.Error
	}
	return &channel, nil
}

func (m DefaultDataManager) CreateChannel(user *model.User, groupName string, name string, description *string) (*model.Channel, error) {
	channel := model.Channel{
		UserId:      null.IntFrom(user.Id),
		GroupName:   groupName,
		Name:        name,
		Description: null.StringFromPtr(description),
		IsActive:    true,
		IsHidden:    false,
	}

	if db := m.db.Save(&channel); db.Error != nil {
		return nil, db.Error
	}

	return &channel, nil
}

func (m DefaultDataManager) UpdateChannel(user *model.User, channelId int64, groupName string, name string, description *string) (*model.Channel, error) {
	channel := model.Channel{}

	if db := m.db.Find(&channel, channelId); db.Error != nil {
		return nil, errors.New("Failed to load channel")
	}

	if !channel.UserId.Valid || user.Id != channel.UserId.Int64 {
		return nil, errors.New("Channel doesn't belong to the user")
	}

	channel.GroupName = groupName
	channel.Name = name
	channel.Description = null.StringFromPtr(description)

	if db := m.db.Save(&channel); db.Error != nil {
		return nil, db.Error
	}

	return &channel, nil
}

func (m DefaultDataManager) DeleteChannel(user *model.User, channelId int64) error {
	channel := model.Channel{}

	if db := m.db.Find(&channel, channelId); db.Error != nil {
		return errors.New("Failed to load channel")
	}

	if !channel.UserId.Valid || user.Id != channel.UserId.Int64 {
		return errors.New("Channel doesn't belong to the user")
	}

	if db := m.db.Delete(&channel); db.Error != nil {
		return db.Error
	}

	return nil
}

func (m DefaultDataManager) Pipes(user *model.User) ([]model.Pipe, error) {
	pipes := []model.Pipe{}

	if user == nil {
		return pipes, errors.New("User cannot be null")
	}

	if db := m.db.Where("user_id = ? AND is_active = TRUE and is_hidden = FALSE", user.Id).Order("created_at").Find(&pipes); db.Error != nil {
		return pipes, db.Error
	}

	return pipes, nil
}

func (m DefaultDataManager) Pipe(user *model.User, pipeId int64) (*model.Pipe, error) {
	if user == nil {
		return nil, errors.New("User cannot be null")
	}

	pipe := model.Pipe{}
	if db := m.db.First(&pipe, pipeId); db.Error != nil {
		return nil, db.Error
	}

	if pipe.UserId != user.Id {
		return nil, errors.New("Invalid user")
	}

	if !pipe.IsActive {
		return nil, errors.New("Pipe is not active")
	}

	if pipe.IsHidden {
		return nil, errors.New("Pipe cannot be hidden")
	}

	return &pipe, nil
}

func (m DefaultDataManager) CreatePipe(user *model.User, groupName string, channelIds []int64) (*model.Pipe, error) {
	if err := m.checkChannelValidity(user, channelIds); err != nil {
		return nil, err
	}

	pipe := model.Pipe{
		UserId:    user.Id,
		Channels:  pq.Int64Array(channelIds),
		GroupName: groupName,
		IsActive:  true,
		IsHidden:  false,
	}

	if db := m.db.Save(&pipe); db.Error != nil {
		return nil, db.Error
	}

	return &pipe, nil
}

func (m DefaultDataManager) UpdatePipe(user *model.User, pipeId int64, groupName string, channelIds []int64) (*model.Pipe, error) {
	if err := m.checkChannelValidity(user, channelIds); err != nil {
		return nil, err
	}

	pipe := model.Pipe{}

	if db := m.db.Find(&pipe, pipeId); db.Error != nil {
		return nil, errors.New("Failed to load pipe")
	}

	if user.Id != pipe.UserId {
		return nil, errors.New("Pipe doesn't belong to the user")
	}

	pipe.GroupName = groupName
	pipe.Channels = channelIds

	if db := m.db.Save(&pipe); db.Error != nil {
		return nil, db.Error
	}

	return &pipe, nil
}

func (m DefaultDataManager) DeletePipe(user *model.User, pipeId int64) error {
	pipe := model.Pipe{}

	if db := m.db.Find(&pipe, pipeId); db.Error != nil {
		return errors.New("Failed to load pipe")
	}

	if user.Id != pipe.UserId {
		return errors.New("Pipe doesn't belong to the user")
	}

	if db := m.db.Delete(&pipe); db.Error != nil {
		return db.Error
	}

	return nil
}

func (m DefaultDataManager) checkChannelValidity(user *model.User, channels []int64) error {
	for _, channelId := range channels {
		channel := model.Channel{}
		if db := m.db.First(&channel, channelId); db.Error != nil {
			return errors.New(fmt.Sprintf("Channel %d doesn't exist", channelId))
		}

		if !channel.UserId.Valid {
			// It's OK to pipe public channels
			continue
		}

		if channel.UserId.Int64 != user.Id {
			return errors.New(fmt.Sprintf("Channel %d doesn't belong to user %d", channelId, user.Id))
		}
	}

	return nil
}
