package handlers

import (
	"context"
	"net/http"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/handlers/request"
	"github.com/gagansingh3785/typio-service/handlers/response"
	"github.com/gagansingh3785/typio-service/registry"
)

func CreateRoomV1Handler(svcRegistry *registry.ServiceRegistry) http.HandlerFunc {
	return Handler(
		func(ctx context.Context, r *http.Request) (*request.CreateRoomV1Request, error) {
			return request.NewCreateRoomV1Request(ctx, r)
		},
		func(ctx context.Context, request *request.CreateRoomV1Request) (*domain.Room, error) {
			return svcRegistry.RoomService.CreateRoom(ctx, request.ToDomain())
		},
		func(ctx context.Context, room *domain.Room) *response.CreateRoomV1Response {
			return response.NewCreateRoomV1Response(room)
		},
	)
}
