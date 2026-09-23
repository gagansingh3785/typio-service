package services

import (
	"context"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/builders"
	
)

type RoomService interface {
	CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error)
}

type roomService struct {
	roomBuilder builders.RoomBuilder
}

func NewRoomService(roomBuilder builders.RoomBuilder) RoomService {
	return &roomService{
		roomBuilder: roomBuilder,
	}
}

func (s *roomService) CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error) {
	return s.roomBuilder.CreateRoom(ctx, room)
}