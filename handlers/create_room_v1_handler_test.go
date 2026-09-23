package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/registry"
	svcmocks "github.com/gagansingh3785/typio-service/services/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CreateRoomV1HandlerSuite struct {
	suite.Suite

	mockService *svcmocks.RoomService
	handler     http.HandlerFunc
}

func TestCreateRoomV1HandlerSuite(t *testing.T) {
	suite.Run(t, new(CreateRoomV1HandlerSuite))
}

func (s *CreateRoomV1HandlerSuite) SetupTest() {
	s.mockService = &svcmocks.RoomService{}
	svcRegistry := &registry.ServiceRegistry{
		RoomService: s.mockService,
	}
	s.handler = CreateRoomV1Handler(svcRegistry)
}

func (s *CreateRoomV1HandlerSuite) doRequest(body string) *http.Response {
	req := httptest.NewRequest(http.MethodPost, "/v1/rooms", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	s.handler(recorder, req)
	return recorder.Result()
}

func (s *CreateRoomV1HandlerSuite) TestSuccess() {
	createdRoom := &domain.Room{UUID: "11111111-1111-1111-1111-111111111111"}
	s.mockService.
		On("CreateRoom", mock.Anything, mock.Anything).
		Return(createdRoom, nil).
		Once()

	resp := s.doRequest(`{"host":"alice"}`)

	assert.Equal(s.T(), http.StatusOK, resp.StatusCode)
	s.mockService.AssertExpectations(s.T())
}

func (s *CreateRoomV1HandlerSuite) TestValidationErrorEmptyHost() {
	resp := s.doRequest(`{"host":""}`)

	assert.Equal(s.T(), http.StatusBadRequest, resp.StatusCode)
	s.mockService.AssertNotCalled(s.T(), "CreateRoom", mock.Anything, mock.Anything)
}

func (s *CreateRoomV1HandlerSuite) TestInvalidJSON() {
	resp := s.doRequest(`{invalid`)

	assert.Equal(s.T(), http.StatusBadRequest, resp.StatusCode)
	s.mockService.AssertNotCalled(s.T(), "CreateRoom", mock.Anything, mock.Anything)
}

func (s *CreateRoomV1HandlerSuite) TestServiceError() {
	s.mockService.
		On("CreateRoom", mock.Anything, mock.Anything).
		Return((*domain.Room)(nil), errors.New("service failed")).
		Once()

	resp := s.doRequest(`{"host":"alice"}`)

	assert.Equal(s.T(), http.StatusInternalServerError, resp.StatusCode)
	s.mockService.AssertExpectations(s.T())
}
