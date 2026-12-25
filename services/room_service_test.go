package services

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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type RoomServiceSuite struct {
	suite.Suite

	ctx      context.Context
	mockRepo *mocks.RoomRepository
	service  RoomService
	testRoom domain.Room
}

func TestRoomServiceSuite(t *testing.T) {
	suite.Run(t, new(RoomServiceSuite))
}

func (s *RoomServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockRepo = &mocks.RoomRepository{}
	s.service = NewRoomService(s.mockRepo)
	s.testRoom = domain.Room{
		Capacity: 5,
		Active:   true,
		Players:  json.RawMessage(`[{"username":"alice","leader":true}]`),
	}
}

func (s *RoomServiceSuite) roomWith(host string, players ...domain.Player) *domain.Room {
	playersJSON, err := json.Marshal(players)
	assert.NoError(s.T(), err)
	return &domain.Room{
		UUID:    "room-1",
		Active:  true,
		Host:    host,
		Players: playersJSON,
	}
}

func (s *RoomServiceSuite) TestCreateRoomSuccess() {
	createdRoom := s.testRoom
	createdRoom.UUID = "11111111-1111-1111-1111-111111111111"

	s.mockRepo.
		On("CreateRoom", s.ctx, s.testRoom).
		Return(&createdRoom, nil).
		Once()

	room, err := s.service.CreateRoom(s.ctx, s.testRoom)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), &createdRoom, room)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestCreateRoomError() {
	expectedErr := errors.New("repo failed")
	s.mockRepo.
		On("CreateRoom", s.ctx, s.testRoom).
		Return((*domain.Room)(nil), expectedErr).
		Once()

	room, err := s.service.CreateRoom(s.ctx, s.testRoom)

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), room)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestJoinRoomNewPlayer() {
	room := s.roomWith("alice", domain.Player{Username: "alice", Leader: true, Token: "alice-token"})
	s.mockRepo.On("GetRoom", s.ctx, "room-1").Return(room, nil).Once()
	s.mockRepo.On("UpdateRoom", s.ctx, mock.AnythingOfType("domain.Room")).Return(&domain.Room{}, nil).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "room-1", Username: "bob"})

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), player)
	assert.Equal(s.T(), "bob", player.Username)
	assert.False(s.T(), player.Leader)
	assert.NotEmpty(s.T(), player.Token)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestJoinRoomExistingPlayerMatchingToken() {
	room := s.roomWith("alice",
		domain.Player{Username: "alice", Leader: true, Token: "alice-token"},
		domain.Player{Username: "bob", Token: "bob-token"},
	)
	s.mockRepo.On("GetRoom", s.ctx, "room-1").Return(room, nil).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "room-1", Username: "bob", Token: "bob-token"})

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), player)
	assert.Equal(s.T(), "bob", player.Username)
	assert.Equal(s.T(), "bob-token", player.Token)
	s.mockRepo.AssertExpectations(s.T())
	s.mockRepo.AssertNotCalled(s.T(), "UpdateRoom", mock.Anything, mock.Anything)
}

func (s *RoomServiceSuite) TestJoinRoomExistingPlayerWrongToken() {
	room := s.roomWith("alice",
		domain.Player{Username: "alice", Leader: true, Token: "alice-token"},
		domain.Player{Username: "bob", Token: "bob-token"},
	)
	s.mockRepo.On("GetRoom", s.ctx, "room-1").Return(room, nil).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "room-1", Username: "bob", Token: "wrong-token"})

	assert.Equal(s.T(), svcerrors.UnauthorizedError, err)
	assert.Nil(s.T(), player)
	s.mockRepo.AssertExpectations(s.T())
	s.mockRepo.AssertNotCalled(s.T(), "UpdateRoom", mock.Anything, mock.Anything)
}

func (s *RoomServiceSuite) TestJoinRoomNotFound() {
	s.mockRepo.On("GetRoom", s.ctx, "missing").Return((*domain.Room)(nil), sql.ErrNoRows).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "missing", Username: "bob"})

	assert.Equal(s.T(), svcerrors.RoomNotFoundError, err)
	assert.Nil(s.T(), player)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestJoinRoomGetRoomError() {
	expectedErr := errors.New("db down")
	s.mockRepo.On("GetRoom", s.ctx, "room-1").Return((*domain.Room)(nil), expectedErr).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "room-1", Username: "bob"})

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), player)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *RoomServiceSuite) TestJoinRoomUpdateError() {
	room := s.roomWith("alice", domain.Player{Username: "alice", Leader: true, Token: "alice-token"})
	expectedErr := errors.New("update failed")
	s.mockRepo.On("GetRoom", s.ctx, "room-1").Return(room, nil).Once()
	s.mockRepo.On("UpdateRoom", s.ctx, mock.AnythingOfType("domain.Room")).Return((*domain.Room)(nil), expectedErr).Once()

	player, err := s.service.JoinRoom(s.ctx, domain.JoinRoomParams{RoomID: "room-1", Username: "bob"})

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), player)
	s.mockRepo.AssertExpectations(s.T())
}
