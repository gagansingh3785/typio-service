package response

import (
	"net/http"

	"github.com/gagansingh3785/typio-service/domain"
)

type CreateRoomV1Response struct {
	UUID string `json:"uuid"`
	Host string `json:"host"`
	Active bool `json:"active"`
	Players []string `json:"players"`
}

func NewCreateRoomV1Response(room *domain.Room) *CreateRoomV1Response {
	return &CreateRoomV1Response{
		UUID: room.UUID,
	}
}

func (resp *CreateRoomV1Response) GetStatus() int {
	return http.StatusOK
}