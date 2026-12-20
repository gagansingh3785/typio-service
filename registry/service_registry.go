package registry

import "github.com/gagansingh3785/typio-service/services"

type ServiceRegistry struct {
	ParagraphService services.ParagraphService
	RoomService      services.RoomService
}

func NewServiceRegistry(builderRegistry *BuilderRegistry) *ServiceRegistry {
	return &ServiceRegistry{
		ParagraphService: services.NewParagraphService(builderRegistry.ParagraphBuilder),
		RoomService:      services.NewRoomService(builderRegistry.RoomBuilder),
	}
}
