package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type RoomSuite struct {
	suite.Suite
}

func TestRoomSuite(t *testing.T) {
	suite.Run(t, new(RoomSuite))
}

func (s *RoomSuite) roomWithPlayers(players ...Player) Room {
	playersJSON, err := json.Marshal(players)
	assert.NoError(s.T(), err)
	return Room{Players: playersJSON}
}

func (s *RoomSuite) TestGetUserByUsernameFound() {
	room := s.roomWithPlayers(
		Player{Username: "alice", Leader: true},
		Player{Username: "bob"},
	)

	player := room.GetUserByUsername("bob")

	assert.NotNil(s.T(), player)
	assert.Equal(s.T(), "bob", player.Username)
}

func (s *RoomSuite) TestGetUserByUsernameNotFound() {
	room := s.roomWithPlayers(Player{Username: "alice"})

	player := room.GetUserByUsername("charlie")

	assert.Nil(s.T(), player)
}

func (s *RoomSuite) TestGetUserByUsernameEmptyPlayers() {
	room := s.roomWithPlayers()

	player := room.GetUserByUsername("alice")

	assert.Nil(s.T(), player)
}

func (s *RoomSuite) TestGetUserByUsernameInvalidJSON() {
	room := Room{Players: json.RawMessage(`not-json`)}

	player := room.GetUserByUsername("alice")

	assert.Nil(s.T(), player)
}
