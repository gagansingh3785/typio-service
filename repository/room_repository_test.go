package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/gagansingh3785/typio-service/appcontext"
	"github.com/gagansingh3785/typio-service/config"
	"github.com/gagansingh3785/typio-service/database"
	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type RoomRepositoryTestSuite struct {
	suite.Suite

	ctx  context.Context
	repo RoomRepository
	db   *database.Database
}

func TestRoomRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(RoomRepositoryTestSuite))
}

func (s *RoomRepositoryTestSuite) SetupSuite() {
	cfg, err := config.SetupConfig("test_application")
	if err != nil {
		s.T().Fatalf("Failed to setup config: %v", err)
	}

	appcontext.Initiate(cfg)
	s.ctx = context.Background()
	s.db = appcontext.GetDatabase()
	s.repo = NewRoomRepository(s.db)
}

func (s *RoomRepositoryTestSuite) TearDownTest() {
	_, err := s.db.DB.Exec("DELETE FROM rooms")
	assert.NoError(s.T(), err)
}

func (s *RoomRepositoryTestSuite) newRoom() domain.Room {
	return domain.Room{
		Capacity: 4,
		Active:   true,
		Players:  json.RawMessage(`[{"username":"alice","leader":true}]`),
	}
}

func (s *RoomRepositoryTestSuite) TestCreateRoom() {
	created, err := s.repo.CreateRoom(s.ctx, s.newRoom())

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), created)
	assert.NotEmpty(s.T(), created.UUID)
	assert.Equal(s.T(), 4, created.Capacity)
	assert.True(s.T(), created.Active)
	assert.JSONEq(s.T(), `[{"username":"alice","leader":true}]`, string(created.Players))
	assert.False(s.T(), created.CreatedAt.IsZero())
	assert.False(s.T(), created.UpdatedAt.IsZero())
}

func (s *RoomRepositoryTestSuite) TestGetRoom() {
	created, err := s.repo.CreateRoom(s.ctx, s.newRoom())
	assert.NoError(s.T(), err)

	fetched, err := s.repo.GetRoom(s.ctx, created.UUID)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), fetched)
	assert.Equal(s.T(), created.UUID, fetched.UUID)
	assert.Equal(s.T(), created.Capacity, fetched.Capacity)
	assert.Equal(s.T(), created.Active, fetched.Active)
	assert.JSONEq(s.T(), string(created.Players), string(fetched.Players))
}

func (s *RoomRepositoryTestSuite) TestGetRoomNotFound() {
	fetched, err := s.repo.GetRoom(s.ctx, "00000000-0000-0000-0000-000000000000")

	assert.Equal(s.T(), sql.ErrNoRows, err)
	assert.Nil(s.T(), fetched)
}

func (s *RoomRepositoryTestSuite) TestUpdateRoom() {
	created, err := s.repo.CreateRoom(s.ctx, s.newRoom())
	assert.NoError(s.T(), err)

	created.Capacity = 8
	created.Active = false
	created.Players = json.RawMessage(`[{"username":"bob","leader":true}]`)

	_, err = s.repo.UpdateRoom(s.ctx, *created)
	assert.NoError(s.T(), err)

	fetched, err := s.repo.GetRoom(s.ctx, created.UUID)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), 8, fetched.Capacity)
	assert.False(s.T(), fetched.Active)
	assert.JSONEq(s.T(), `[{"username":"bob","leader":true}]`, string(fetched.Players))
}

func (s *RoomRepositoryTestSuite) TestDeleteRoom() {
	created, err := s.repo.CreateRoom(s.ctx, s.newRoom())
	assert.NoError(s.T(), err)

	err = s.repo.DeleteRoom(s.ctx, created.UUID)
	assert.NoError(s.T(), err)

	fetched, err := s.repo.GetRoom(s.ctx, created.UUID)
	assert.Equal(s.T(), sql.ErrNoRows, err)
	assert.Nil(s.T(), fetched)
}

func (s *RoomRepositoryTestSuite) TestDeleteRoomNotFound() {
	err := s.repo.DeleteRoom(s.ctx, "00000000-0000-0000-0000-000000000000")

	assert.Equal(s.T(), sql.ErrNoRows, err)
}
