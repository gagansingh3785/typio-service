package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/registry"
	svcmocks "github.com/gagansingh3785/typio-service/services/mocks"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type JoinRoomV1HandlerSuite struct {
	suite.Suite

	mockService *svcmocks.RoomService
	handler     http.HandlerFunc
}

func TestJoinRoomV1HandlerSuite(t *testing.T) {
	suite.Run(t, new(JoinRoomV1HandlerSuite))
}

func (s *JoinRoomV1HandlerSuite) SetupTest() {
	s.mockService = &svcmocks.RoomService{}
	svcRegistry := &registry.ServiceRegistry{
		RoomService: s.mockService,
	}
	s.handler = JoinRoomV1Handler(svcRegistry)
}

func (s *JoinRoomV1HandlerSuite) doRequest(roomID, body string) *http.Response {
	req := httptest.NewRequest(http.MethodPost, "/v1/rooms/"+roomID+"/join", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID})
	recorder := httptest.NewRecorder()
	s.handler(recorder, req)
	return recorder.Result()
}

func (s *JoinRoomV1HandlerSuite) TestSuccess() {
	s.mockService.
		On("JoinRoom", mock.Anything, domain.JoinRoomParams{RoomID: "room-1", Username: "bob", Token: "bob-token"}).
		Return(&domain.Player{Username: "bob", Token: "bob-token"}, nil).
		Once()

	resp := s.doRequest("room-1", `{"username":"bob","token":"bob-token"}`)

	assert.Equal(s.T(), http.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	assert.NoError(s.T(), err)
	assert.JSONEq(s.T(), `{"token":"bob-token"}`, string(body))
	s.mockService.AssertExpectations(s.T())
}

func (s *JoinRoomV1HandlerSuite) TestValidationErrorMissingUsername() {
	resp := s.doRequest("room-1", `{"username":""}`)

	assert.Equal(s.T(), http.StatusBadRequest, resp.StatusCode)
	s.mockService.AssertNotCalled(s.T(), "JoinRoom", mock.Anything, mock.Anything)
}

func (s *JoinRoomV1HandlerSuite) TestInvalidJSON() {
	resp := s.doRequest("room-1", `{invalid`)

	assert.Equal(s.T(), http.StatusBadRequest, resp.StatusCode)
	s.mockService.AssertNotCalled(s.T(), "JoinRoom", mock.Anything, mock.Anything)
}

func (s *JoinRoomV1HandlerSuite) TestUnauthorized() {
	s.mockService.
		On("JoinRoom", mock.Anything, mock.Anything).
		Return((*domain.Player)(nil), svcerrors.UnauthorizedError).
		Once()

	resp := s.doRequest("room-1", `{"username":"bob","token":"wrong"}`)

	assert.Equal(s.T(), http.StatusUnauthorized, resp.StatusCode)
	s.mockService.AssertExpectations(s.T())
}

func (s *JoinRoomV1HandlerSuite) TestRoomNotFound() {
	s.mockService.
		On("JoinRoom", mock.Anything, mock.Anything).
		Return((*domain.Player)(nil), svcerrors.RoomNotFoundError).
		Once()

	resp := s.doRequest("room-1", `{"username":"bob"}`)

	assert.Equal(s.T(), http.StatusNotFound, resp.StatusCode)
	s.mockService.AssertExpectations(s.T())
}
