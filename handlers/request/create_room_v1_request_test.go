package request

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagansingh3785/typio-service/constants"
	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type CreateRoomV1RequestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestCreateRoomV1RequestSuite(t *testing.T) {
	suite.Run(t, new(CreateRoomV1RequestSuite))
}

func (s *CreateRoomV1RequestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *CreateRoomV1RequestSuite) TestNewCreateRoomV1Request() {
	httpReq := httptest.NewRequest(http.MethodPost, "/v1/rooms", strings.NewReader(`{"host":"alice"}`))

	req, err := NewCreateRoomV1Request(s.ctx, httpReq)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), req)
	assert.Equal(s.T(), "alice", req.Host)
}

func (s *CreateRoomV1RequestSuite) TestNewCreateRoomV1RequestInvalidJSON() {
	httpReq := httptest.NewRequest(http.MethodPost, "/v1/rooms", strings.NewReader(`{invalid`))

	req, err := NewCreateRoomV1Request(s.ctx, httpReq)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), req)
}

func (s *CreateRoomV1RequestSuite) TestValidateSuccess() {
	req := &CreateRoomV1Request{Host: "alice"}

	err := req.Validate()

	assert.NoError(s.T(), err)
}

func (s *CreateRoomV1RequestSuite) TestValidateEmptyHost() {
	req := &CreateRoomV1Request{Host: "   "}

	err := req.Validate()

	assert.Error(s.T(), err)
}

func (s *CreateRoomV1RequestSuite) TestToDomain() {
	req := &CreateRoomV1Request{Host: "alice"}

	room := req.ToDomain()

	assert.Equal(s.T(), constants.RoomCapacity, room.Capacity)
	assert.True(s.T(), room.Active)
	assert.Equal(s.T(), "alice", room.Host)

	var players []domain.Player
	assert.NoError(s.T(), json.Unmarshal(room.Players, &players))
	assert.Len(s.T(), players, 1)
	assert.Equal(s.T(), "alice", players[0].Username)
	assert.True(s.T(), players[0].Leader)
	assert.Equal(s.T(), domain.PlayerStateNotReady, players[0].State)
	assert.True(s.T(), players[0].Connected)
	assert.NotEmpty(s.T(), players[0].Token)
}
