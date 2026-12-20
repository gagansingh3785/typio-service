package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/gagansingh3785/typio-service/database"
	"github.com/gagansingh3785/typio-service/domain"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error)
	GetRoom(ctx context.Context, uuid string) (*domain.Room, error)
	UpdateRoom(ctx context.Context, room domain.Room) (*domain.Room, error)
	DeleteRoom(ctx context.Context, uuid string) error
}

type roomRepo struct {
	baseRepository BaseRepository
	txRunner       TxRunner
}

func NewRoomRepository(db *database.Database) RoomRepository {
	return &roomRepo{
		baseRepository: NewBaseRepository(db.DB),
		txRunner:       NewTxRunner(db.DB),
	}
}

func (r *roomRepo) CreateRoom(ctx context.Context, room domain.Room) (*domain.Room, error) {
	createdRoom := &domain.Room{}
	if err := r.baseRepository.NamedQueryRow(ctx, nil, CreateRoomQuery, createdRoom, map[string]any{
		"capacity":   room.Capacity,
		"active":     room.Active,
		"players":    room.Players,
		"created_at": time.Now(),
		"updated_at": time.Now(),
		"host":       room.Host,
	}); err != nil {
		return nil, err
	}
	return createdRoom, nil
}

func (r *roomRepo) GetRoom(ctx context.Context, uuid string) (*domain.Room, error) {
	room := &domain.Room{}
	if err := r.baseRepository.NamedGetRow(ctx, nil, GetRoomByIDQuery, room, map[string]any{
		"uuid": uuid,
	}); err != nil {
		return nil, err
	}
	return room, nil
}

func (r *roomRepo) UpdateRoom(ctx context.Context, room domain.Room) (*domain.Room, error) {
	updatedRoom := &domain.Room{}
	if err := r.baseRepository.NamedQueryRow(ctx, nil, UpdateRoomQuery, updatedRoom, map[string]any{
		"uuid":       room.UUID,
		"capacity":   room.Capacity,
		"active":     room.Active,
		"players":    room.Players,
		"host":       room.Host,
		"updated_at": time.Now(),
	}); err != nil {
		return nil, err
	}
	return updatedRoom, nil
}

func (r *roomRepo) DeleteRoom(ctx context.Context, uuid string) error {
	rowsAffected, err := r.baseRepository.NamedExec(ctx, nil, DeleteRoomQuery, map[string]any{
		"uuid": uuid,
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
