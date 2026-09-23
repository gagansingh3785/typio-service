package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/gagansingh3785/typio-service/builders/mocks"
	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type RoomServiceSuite struct {
	suite.Suite

	ctx         context.Context
	mockBuilder *mocks.RoomBuilder
	service     RoomService
	testRoom    domain.Room
}

func (s *RoomServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockBuilder = &mocks.RoomBuilder{}
	s.service = NewRoomService(s.mockBuilder)
	s.testRoom = domain.Room{
		Capacity: 5,
		Active:   true,
		Players:  json.RawMessage(`[{"username":"alice","leader":true}]`),
	}
}

func (s *RoomServiceSuite) TestCreateRoomSuccess() {
	createdRoom := s.testRoom
	createdRoom.UUID = "11111111-1111-1111-1111-111111111111"

	s.mockBuilder.
		On("CreateRoom", s.ctx, s.testRoom).
		Return(&createdRoom, nil).
		Once()

	room, err := s.service.CreateRoom(s.ctx, s.testRoom)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), &createdRoom, room)
	s.mockBuilder.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestCreateRoomError() {
	expectedErr := errors.New("builder failed")
	s.mockBuilder.
		On("CreateRoom", s.ctx, s.testRoom).
		Return((*domain.Room)(nil), expectedErr).
		Once()

	room, err := s.service.CreateRoom(s.ctx, s.testRoom)

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), room)
	s.mockBuilder.AssertExpectations(s.T())
}

func TestRoomServiceSuite(t *testing.T) {
	suite.Run(t, new(RoomServiceSuite))
}
