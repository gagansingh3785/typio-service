package builders

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type RoomBuilderSuite struct {
	suite.Suite

	ctx      context.Context
	mockRepo *mocks.RoomRepository
	builder  RoomBuilder
	testRoom domain.Room
}

func (s *RoomBuilderSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockRepo = &mocks.RoomRepository{}
	s.builder = NewRoomBuilder(s.mockRepo)
	s.testRoom = domain.Room{
		Capacity: 4,
		Active:   true,
		Players:  json.RawMessage(`[{"username":"alice","leader":true}]`),
	}
}

func (s *RoomBuilderSuite) TestCreateRoomSuccess() {
	createdRoom := s.testRoom
	createdRoom.UUID = "11111111-1111-1111-1111-111111111111"

	s.mockRepo.
		On("CreateRoom", s.ctx, s.testRoom).
		Return(&createdRoom, nil).
		Once()

	room, err := s.builder.CreateRoom(s.ctx, s.testRoom)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), &createdRoom, room)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomBuilderSuite) TestCreateRoomNotFound() {
	s.mockRepo.
		On("CreateRoom", s.ctx, s.testRoom).
		Return((*domain.Room)(nil), sql.ErrNoRows).
		Once()

	room, err := s.builder.CreateRoom(s.ctx, s.testRoom)

	assert.Equal(s.T(), svcerrors.RoomNotFoundError, err)
	assert.Nil(s.T(), room)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomBuilderSuite) TestCreateRoomError() {
	mockErr := errors.New("repo error")
	s.mockRepo.
		On("CreateRoom", s.ctx, s.testRoom).
		Return((*domain.Room)(nil), mockErr).
		Once()

	room, err := s.builder.CreateRoom(s.ctx, s.testRoom)

	assert.Equal(s.T(), mockErr, err)
	assert.Nil(s.T(), room)
	s.mockRepo.AssertExpectations(s.T())
}

func TestRoomBuilderSuite(t *testing.T) {
	suite.Run(t, new(RoomBuilderSuite))
}
