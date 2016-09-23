package manager_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yezooz/null"
	"gitlab.com/epicglue/epicglue/app/helpers"
	"gitlab.com/epicglue/epicglue/app/manager"
	"gitlab.com/epicglue/epicglue/app/model"
)

// TODO: make tests parallelable
//       create ad-hoc databases?

// TODO: test sending null user where it's mandatory

// TODO: move common parts

func TestDefaultDataManager_Channels(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm       manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		channels []model.Channel
		err      error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch4 := model.Channel{GroupName: "hidden", Name: "hidden channel", IsActive: true, IsHidden: true, MinRefresh: 300}
	ch5 := model.Channel{UserId: null.IntFrom(u2.Id), GroupName: "not_active", Name: "not active channel", IsActive: false, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2).Save(&ch3).Save(&ch4).Save(&ch5)

	// Tests for two users, second should see only public channels
	channels, err = dm.Channels(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, channels, 3)
	ChannelsAreEqual(t, ch1, channels[0])
	ChannelsAreEqual(t, ch2, channels[1])
	ChannelsAreEqual(t, ch3, channels[2])

	channels, err = dm.Channels(&u2)
	assert.Nil(t, err, err)
	assert.Len(t, channels, 2)
	ChannelsAreEqual(t, ch1, channels[0])
	ChannelsAreEqual(t, ch2, channels[1])
}

func TestDefaultDataManager_Channel(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm       manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		channels []model.Channel
		err      error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	DB.Save(&u1)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2)

	// Test
	channels, err = dm.Channels(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, channels, 2)
	ChannelsAreEqual(t, ch1, channels[0])
	ChannelsAreEqual(t, ch2, channels[1])

	getCh1, err := dm.Channel(&u1, ch1.Id)
	assert.Nil(t, err, err)
	assert.NotNil(t, getCh1)
	ChannelsAreEqual(t, ch1, *getCh1)
}

func TestDefaultDataManager_CreateChannel(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm       manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		channel  *model.Channel
		channels []model.Channel
		err      error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	DB.Save(&u1)

	// Test
	channel, err = dm.CreateChannel(&u1, "group", "name", nil)
	channels, err = dm.Channels(&u1)

	assert.Nil(t, err, err)
	assert.Len(t, channels, 1)
	assert.True(t, channel.UserId.Valid)
	assert.Equal(t, channel.UserId.Int64, u1.Id)
	assert.False(t, channel.ServiceProfileId.Valid)
	assert.Equal(t, "group", channel.GroupName)
	assert.Equal(t, "name", channel.Name)
	assert.False(t, channel.Description.Valid)
	assert.True(t, channel.IsActive)
	assert.False(t, channel.IsHidden)

	desc := "description"
	channel, err = dm.CreateChannel(&u1, "group", "name2", &desc)
	channels, err = dm.Channels(&u1)

	assert.Nil(t, err, err)
	assert.Len(t, channels, 2)
	assert.True(t, channel.Description.Valid)
	assert.Equal(t, "description", channel.Description.String)
}

func TestDefaultDataManager_UpdateChannel(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm       manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		ch1      int64
		ch2      int64
		channel  *model.Channel
		channels []model.Channel
		err      error
		desc     string = "description"
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	// Validate test data
	channel, err = dm.CreateChannel(&u1, "group", "name", nil)
	ch1 = channel.Id
	assert.Nil(t, err, err)
	assert.NotNil(t, channel)

	channel, err = dm.CreateChannel(&u2, "group2", "name2", nil)
	ch2 = channel.Id
	assert.Nil(t, err, err)
	assert.NotNil(t, channel)

	channels, err = dm.Channels(&u1)
	assert.Len(t, channels, 1)
	channels, err = dm.Channels(&u2)
	assert.Len(t, channels, 1)

	// Tests

	// Try to update other user's channel
	channel, err = dm.UpdateChannel(&u2, ch1, "group33", "name33", &desc)
	assert.NotNil(t, err)
	assert.Nil(t, channel)

	// Update channel with description and do fresh GET then compare values
	channel, err = dm.UpdateChannel(&u1, ch1, "group33", "name33", &desc)
	freshChannel, err2 := dm.Channel(&u1, ch1)

	assert.Nil(t, err, err)
	assert.Nil(t, err2)
	assert.Equal(t, "group33", channel.GroupName)
	assert.Equal(t, "group33", freshChannel.GroupName)
	assert.Equal(t, "name33", channel.Name)
	assert.Equal(t, "name33", freshChannel.Name)
	assert.True(t, channel.Description.Valid)
	assert.True(t, freshChannel.Description.Valid)
	assert.Equal(t, desc, channel.Description.String)
	assert.Equal(t, desc, freshChannel.Description.String)

	// Update channel without description and do fresh GET then compare values
	channel, err = dm.UpdateChannel(&u2, ch2, "group33", "name33", nil)
	freshChannel, err2 = dm.Channel(&u2, ch2)

	assert.Nil(t, err, err)
	assert.Nil(t, err2)
	assert.Equal(t, "group33", channel.GroupName)
	assert.Equal(t, "group33", freshChannel.GroupName)
	assert.Equal(t, "name33", channel.Name)
	assert.Equal(t, "name33", freshChannel.Name)
	assert.False(t, channel.Description.Valid)
	assert.False(t, freshChannel.Description.Valid)
}

func TestDefaultDataManager_DeleteChannel(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm       manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		ch1      int64
		channel  *model.Channel
		channels []model.Channel
		err      error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	// Validate test data
	channel, err = dm.CreateChannel(&u1, "group", "name", nil)
	ch1 = channel.Id
	assert.Nil(t, err, err)
	assert.NotNil(t, channel)

	channel, err = dm.CreateChannel(&u2, "group2", "name2", nil)
	assert.Nil(t, err, err)
	assert.NotNil(t, channel)

	channels, err = dm.Channels(&u1)
	assert.Len(t, channels, 1)
	channels, err = dm.Channels(&u2)
	assert.Len(t, channels, 1)

	// Tests

	// Try to delete other user's channel
	err = dm.DeleteChannel(&u2, ch1)
	assert.NotNil(t, err)

	// Try to delete unexisting channel
	err = dm.DeleteChannel(&u2, 1000)
	assert.NotNil(t, err)

	// Delete channel and check if it's gone
	err = dm.DeleteChannel(&u1, ch1)
	freshChannel, err2 := dm.Channel(&u1, ch1)

	assert.Nil(t, err, err)
	assert.Nil(t, freshChannel)
	assert.NotNil(t, err2)

	channels, err = dm.Channels(&u1)
	assert.Len(t, channels, 0)
	channels, err = dm.Channels(&u2)
	assert.Len(t, channels, 1)
}

func TestDefaultDataManager_Pipes(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm    manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		pipes []model.Pipe
		err   error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch4 := model.Channel{GroupName: "hidden", Name: "hidden channel", IsActive: true, IsHidden: true, MinRefresh: 300}
	ch5 := model.Channel{UserId: null.IntFrom(u2.Id), GroupName: "not_active", Name: "not active channel", IsActive: false, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2).Save(&ch3).Save(&ch4).Save(&ch5)

	p1 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id, ch2.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	p2 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	p3 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id}, GroupName: "group", IsActive: false, IsHidden: false}
	p4 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id}, GroupName: "group", IsActive: true, IsHidden: true}
	p5 := model.Pipe{UserId: u2.Id, Channels: []int64{ch4.Id, ch5.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	DB.Save(&p1).Save(&p2).Save(&p3).Save(&p4).Save(&p5)

	// Tests for two users
	pipes, err = dm.Pipes(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 2)
	PipesAreEqual(t, p1, pipes[0])
	PipesAreEqual(t, p2, pipes[1])

	pipes, err = dm.Pipes(&u2)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)
	PipesAreEqual(t, p5, pipes[0])
}

func TestDefaultDataManager_Pipe(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm   manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		pipe *model.Pipe
		err  error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch4 := model.Channel{GroupName: "hidden", Name: "hidden channel", IsActive: true, IsHidden: true, MinRefresh: 300}
	ch5 := model.Channel{UserId: null.IntFrom(u2.Id), GroupName: "not_active", Name: "not active channel", IsActive: false, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2).Save(&ch3).Save(&ch4).Save(&ch5)

	p1 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id, ch2.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	p2 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id}, GroupName: "group", IsActive: false, IsHidden: false}
	p3 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id}, GroupName: "group", IsActive: true, IsHidden: true}
	p4 := model.Pipe{UserId: u2.Id, Channels: []int64{ch4.Id, ch5.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	DB.Save(&p1).Save(&p2).Save(&p3).Save(&p4)

	// Tests
	pipe, err = dm.Pipe(&u1, p1.Id)
	assert.Nil(t, err, err)
	PipesAreEqual(t, p1, *pipe)

	pipe, err = dm.Pipe(&u1, p2.Id)
	assert.NotNil(t, err)
	assert.Nil(t, pipe)

	pipe, err = dm.Pipe(&u1, p3.Id)
	assert.NotNil(t, err)
	assert.Nil(t, pipe)

	pipe, err = dm.Pipe(&u1, p4.Id)
	assert.NotNil(t, err)
	assert.Nil(t, pipe)

	pipe, err = dm.Pipe(&u2, p4.Id)
	assert.Nil(t, err, err)
	PipesAreEqual(t, p4, *pipe)
}

func TestDefaultDataManager_CreatePipe(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm    manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		pipes []model.Pipe
		pipe  *model.Pipe
		err   error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch4 := model.Channel{GroupName: "hidden", Name: "hidden channel", IsActive: true, IsHidden: true, MinRefresh: 300}
	ch5 := model.Channel{UserId: null.IntFrom(u2.Id), GroupName: "not_active", Name: "not active channel", IsActive: false, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2).Save(&ch3).Save(&ch4).Save(&ch5)

	// Tests

	// Create
	pipe, err = dm.CreatePipe(&u1, "name", []int64{ch1.Id, ch2.Id})

	assert.Nil(t, err, err)
	assert.NotNil(t, pipe)
	assert.Equal(t, "name", pipe.GroupName)
	assert.Equal(t, []int64{ch1.Id, ch2.Id}, []int64(pipe.Channels))

	// Pipe channel not owned by the user
	pipe, err = dm.CreatePipe(&u1, "name", []int64{ch1.Id, ch5.Id, ch2.Id})

	assert.Nil(t, pipe, "Cannot pipe some else's channel")
	assert.NotNil(t, err)

	pipes, err = dm.Pipes(&u1)

	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)
}

func TestDefaultDataManager_UpdatePipe(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm   manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		pipe *model.Pipe
		err  error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2)

	// Tests

	// Create
	pipe, err = dm.CreatePipe(&u1, "name", []int64{ch1.Id, ch2.Id})

	assert.Nil(t, err, err)
	assert.NotNil(t, pipe)
	assert.Equal(t, "name", pipe.GroupName)
	assert.Equal(t, []int64{ch1.Id, ch2.Id}, []int64(pipe.Channels))

	// Pipe channel not owned by the user
	pipe, err = dm.UpdatePipe(&u2, ch1.Id, "new name", []int64{ch1.Id})

	assert.Nil(t, pipe, "Cannot pipe some else's channel")
	assert.NotNil(t, err)

	pipe, err = dm.UpdatePipe(&u1, ch1.Id, "new name", []int64{ch1.Id})

	assert.Nil(t, err, err)
	assert.NotNil(t, pipe)
	assert.Equal(t, "new name", pipe.GroupName)
	assert.Equal(t, []int64{ch1.Id}, []int64(pipe.Channels))
}

func TestDefaultDataManager_DeletePipe(t *testing.T) {
	suffix := helpers.RandomString(8)
	setup(suffix)
	defer tearDown(suffix)

	var (
		dm    manager.DataManager = manager.NewManagerWithConnectors(DB, nil).Data()
		pipes []model.Pipe
		err   error
	)

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2)

	p1 := model.Pipe{UserId: u1.Id, Channels: []int64{ch1.Id, ch2.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	p2 := model.Pipe{UserId: u2.Id, Channels: []int64{ch2.Id}, GroupName: "group", IsActive: true, IsHidden: false}
	DB.Save(&p1).Save(&p2)

	// Check test data
	pipes, err = dm.Pipes(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)
	PipesAreEqual(t, p1, pipes[0])

	pipes, err = dm.Pipes(&u2)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)
	PipesAreEqual(t, p2, pipes[0])

	// Test

	// Try to delete some else's pipe
	err = dm.DeletePipe(&u1, p2.Id)
	assert.NotNil(t, err)

	pipes, err = dm.Pipes(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)

	pipes, err = dm.Pipes(&u2)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)

	// Delete my pipe
	err = dm.DeletePipe(&u1, p1.Id)
	assert.Nil(t, err)

	pipes, err = dm.Pipes(&u1)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 0)

	pipes, err = dm.Pipes(&u2)
	assert.Nil(t, err, err)
	assert.Len(t, pipes, 1)
}

// Helpers

func ChannelsAreEqual(t *testing.T, a model.Channel, b model.Channel) {
	// Round times since Postgres rounds to nearest millisecond
	// also convert to UTC to avoid timezone confusion
	a.CreatedAt = a.CreatedAt.Round(time.Millisecond).UTC()
	b.CreatedAt = b.CreatedAt.Round(time.Millisecond).UTC()
	if a.UpdatedAt.Valid {
		a.UpdatedAt.Time = a.UpdatedAt.Time.Round(time.Millisecond).UTC()
		b.UpdatedAt.Time = b.UpdatedAt.Time.Round(time.Millisecond).UTC()
	}

	assert.EqualValues(t, a, b)
}

func PipesAreEqual(t *testing.T, a model.Pipe, b model.Pipe) {
	// Round times since Postgres rounds to nearest millisecond
	// also convert to UTC to avoid timezone confusion
	a.CreatedAt = a.CreatedAt.Round(time.Millisecond).UTC()
	b.CreatedAt = b.CreatedAt.Round(time.Millisecond).UTC()
	if a.UpdatedAt.Valid {
		a.UpdatedAt.Time = a.UpdatedAt.Time.Round(time.Millisecond).UTC()
		b.UpdatedAt.Time = b.UpdatedAt.Time.Round(time.Millisecond).UTC()
	}

	assert.EqualValues(t, a, b)
}
