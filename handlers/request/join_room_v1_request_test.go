package request

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type JoinRoomV1RequestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestJoinRoomV1RequestSuite(t *testing.T) {
	suite.Run(t, new(JoinRoomV1RequestSuite))
}

func (s *JoinRoomV1RequestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *JoinRoomV1RequestSuite) newHTTPRequest(roomID, body string) *http.Request {
	httpReq := httptest.NewRequest(http.MethodPost, "/v1/rooms/"+roomID+"/join", strings.NewReader(body))
	return mux.SetURLVars(httpReq, map[string]string{"roomId": roomID})
}

func (s *JoinRoomV1RequestSuite) TestNewJoinRoomV1Request() {
	httpReq := s.newHTTPRequest("room-1", `{"username":"bob","token":"bob-token"}`)

	req, err := NewJoinRoomV1Request(s.ctx, httpReq)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), req)
	assert.Equal(s.T(), "room-1", req.RoomID)
	assert.Equal(s.T(), "bob", req.Username)
	assert.Equal(s.T(), "bob-token", req.Token)
}

func (s *JoinRoomV1RequestSuite) TestNewJoinRoomV1RequestInvalidJSON() {
	httpReq := s.newHTTPRequest("room-1", `{invalid`)

	req, err := NewJoinRoomV1Request(s.ctx, httpReq)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), req)
}

func (s *JoinRoomV1RequestSuite) TestValidateSuccess() {
	req := &JoinRoomV1Request{RoomID: "room-1", Username: "bob"}

	assert.NoError(s.T(), req.Validate())
}

func (s *JoinRoomV1RequestSuite) TestValidateMissingRoomID() {
	req := &JoinRoomV1Request{RoomID: "   ", Username: "bob"}

	assert.Error(s.T(), req.Validate())
}

func (s *JoinRoomV1RequestSuite) TestValidateMissingUsername() {
	req := &JoinRoomV1Request{RoomID: "room-1", Username: "  "}

	assert.Error(s.T(), req.Validate())
}
