package response

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type CreateRoomV1ResponseSuite struct {
	suite.Suite
}

func TestCreateRoomV1ResponseSuite(t *testing.T) {
	suite.Run(t, new(CreateRoomV1ResponseSuite))
}

func (s *CreateRoomV1ResponseSuite) roomWith(host string, players ...domain.Player) *domain.Room {
	playersJSON, err := json.Marshal(players)
	assert.NoError(s.T(), err)
	return &domain.Room{
		UUID:    "11111111-1111-1111-1111-111111111111",
		Active:  true,
		Host:    host,
		Players: playersJSON,
	}
}

func (s *CreateRoomV1ResponseSuite) TestNewCreateRoomV1Response() {
	room := s.roomWith(
		"alice",
		domain.Player{Username: "alice", Leader: true, Token: "host-token"},
		domain.Player{Username: "bob", Token: "bob-token"},
	)

	resp := NewCreateRoomV1Response(room)

	assert.NotNil(s.T(), resp)
	assert.Equal(s.T(), room.UUID, resp.UUID)
	assert.Equal(s.T(), "alice", resp.Host)
	assert.Equal(s.T(), "host-token", resp.Token)
	assert.True(s.T(), resp.Active)

	assert.Len(s.T(), resp.Players, 2)
	assert.Equal(s.T(), "alice", resp.Players[0].Username)
	assert.True(s.T(), resp.Players[0].Host)
	assert.Equal(s.T(), "bob", resp.Players[1].Username)
	assert.False(s.T(), resp.Players[1].Host)
}

func (s *CreateRoomV1ResponseSuite) TestNewCreateRoomV1ResponseSinglePlayer() {
	room := s.roomWith("alice", domain.Player{Username: "alice", Leader: true, Token: "host-token"})

	resp := NewCreateRoomV1Response(room)

	assert.Equal(s.T(), "alice", resp.Host)
	assert.Equal(s.T(), "host-token", resp.Token)
	assert.Len(s.T(), resp.Players, 1)
	assert.Equal(s.T(), "alice", resp.Players[0].Username)
	assert.True(s.T(), resp.Players[0].Host)
}

func (s *CreateRoomV1ResponseSuite) TestGetStatus() {
	room := s.roomWith("alice", domain.Player{Username: "alice"})

	resp := NewCreateRoomV1Response(room)

	assert.Equal(s.T(), http.StatusOK, resp.GetStatus())
}
