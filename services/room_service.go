package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/repository"
)

type RoomService interface {
	CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error)
	JoinRoom(ctx context.Context, params domain.JoinRoomParams) (*domain.Player, error)
}

type roomService struct {
	roomRepository repository.RoomRepository
}

func NewRoomService(roomRepository repository.RoomRepository) RoomService {
	return &roomService{
		roomRepository: roomRepository,
	}
}

func (s *roomService) CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error) {
	return s.roomRepository.CreateRoom(ctx, room)
}

func (s *roomService) JoinRoom(ctx context.Context, params domain.JoinRoomParams) (*domain.Player, error) {
	room, err := s.roomRepository.GetRoom(ctx, params.RoomID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, svcerrors.RoomNotFoundError
		}
		return nil, err
	}

	if existingPlayer := room.GetUserByUsername(params.Username); existingPlayer != nil {
		if existingPlayer.Token != params.Token {
			return nil, svcerrors.UnauthorizedError
		}
		return existingPlayer, nil
	}

	newPlayer := domain.NewPlayer(params.Username, false)
	if err := room.AddPlayer(*newPlayer); err != nil {
		return nil, err
	}

	if _, err := s.roomRepository.UpdateRoom(ctx, *room); err != nil {
		return nil, err
	}

	return newPlayer, nil
}
