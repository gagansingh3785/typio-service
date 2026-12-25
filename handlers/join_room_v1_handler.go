package handlers

import (
	"context"
	"net/http"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/handlers/request"
	"github.com/gagansingh3785/typio-service/handlers/response"
	"github.com/gagansingh3785/typio-service/registry"
)

func JoinRoomV1Handler(svcRegistry *registry.ServiceRegistry) http.HandlerFunc {
	return Handler(
		func(ctx context.Context, r *http.Request) (*request.JoinRoomV1Request, error) {
			return request.NewJoinRoomV1Request(ctx, r)
		},
		func(ctx context.Context, req *request.JoinRoomV1Request) (*domain.Player, error) {
			return svcRegistry.RoomService.JoinRoom(ctx, domain.JoinRoomParams{
				RoomID:   req.RoomID,
				Username: req.Username,
				Token:    req.Token,
			})
		},
		func(ctx context.Context, player *domain.Player) *response.JoinRoomV1Response {
			return response.NewJoinRoomV1Response(player)
		},
	)
}
