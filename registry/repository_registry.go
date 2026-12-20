package registry

import (
	"github.com/gagansingh3785/typio-service/database"
	"github.com/gagansingh3785/typio-service/repository"
)

type RepositoryRegistry struct {
	ParagraphRepository repository.Repository
	RoomRepository      repository.RoomRepository
}

func NewRepositoryRegistry(db *database.Database) *RepositoryRegistry {
	return &RepositoryRegistry{
		ParagraphRepository: repository.NewRepository(db),
		RoomRepository:      repository.NewRoomRepository(db),
	}
}
