package channel

import (
	"github.com/pkg/errors"
	"github.com/uber-go/zap"
	"gitlab.com/epicglue/epicglue/app/helpers"
	"gitlab.com/epicglue/epicglue/app/manager"
	"gitlab.com/epicglue/epicglue/app/model"
	r "gopkg.in/dancannon/gorethink.v2"
)

var (
	channelTableName = "channel"
	log              = zap.New(zap.NewJSONEncoder(zap.NoTime()))
)

type Manager struct {
	session r.QueryExecutor
	user    *model.User
}

func NewChannelManager(session r.QueryExecutor, user *model.User) (manager.Channel, error) {
	if session == nil {
		return nil, errors.New("Active session is required")
	}

	if user == nil {
		return nil, errors.New("User is required")
	}

	return &Manager{
		session: session,
		user:    user,
	}, nil
}

func (m Manager) Get(channelID model.ChannelID) (*model.Channel, error) {
	res, err := r.Table(channelTableName).Get(channelID).Run(m.session)

	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	channel := model.Channel{}
	err = res.One(&channel)

	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	if channel.UserID.Valid && model.UserID(channel.UserID.Int64) != m.user.ID {
		log.Error(helpers.ERR_WRONG_CHANNEL_OWNER, zap.Int64("owner", channel.UserID.Int64), zap.Int64("user", int64(m.user.ID)))
		return nil, errors.New(helpers.ERR_WRONG_CHANNEL_OWNER)
	}

	return &channel, nil
}

func (m Manager) All() ([]model.Channel, error) {
	panic("Not implemented")
}

func (m Manager) Create(channel model.Channel) (*model.Channel, error) {
	panic("Not implemented")
}

func (m Manager) Update(channel model.Channel) (*model.Channel, error) {
	panic("Not implemented")
}

func (m Manager) Delete(channelID model.ChannelID) error {
	panic("Not implemented")
}
