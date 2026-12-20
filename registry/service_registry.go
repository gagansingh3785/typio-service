package registry

import "github.com/gagansingh3785/typio-service/services"

type ServiceRegistry struct {
	ParagraphService services.ParagraphService
	RoomService      services.RoomService
}

func NewServiceRegistry(repoRegistry *RepositoryRegistry) *ServiceRegistry {
	return &ServiceRegistry{
		ParagraphService: services.NewParagraphService(repoRegistry.ParagraphRepository),
		RoomService:      services.NewRoomService(repoRegistry.RoomRepository),
	}
}
