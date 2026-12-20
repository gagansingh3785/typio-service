package builders

import (
	"context"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/repository"
)

type RoomBuilder interface {
	CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error)
}

type roomBuilder struct {
	roomRepository repository.RoomRepository
}

func NewRoomBuilder(roomRepository repository.RoomRepository) RoomBuilder {
	return &roomBuilder{
		roomRepository: roomRepository,
	}
}

func (b *roomBuilder) CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error) {
	createdRoom, err := b.roomRepository.CreateRoom(ctx, room)
	if err != nil {
		return nil, err
	}
	return createdRoom, nil
}
