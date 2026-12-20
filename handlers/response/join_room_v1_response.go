package response

import (
	"net/http"

	"github.com/gagansingh3785/typio-service/domain"
)

type JoinRoomV1Response struct {
	Token string `json:"token"`
}

func NewJoinRoomV1Response(player *domain.Player) *JoinRoomV1Response {
	return &JoinRoomV1Response{
		Token: player.Token,
	}
}

func (resp *JoinRoomV1Response) GetStatus() int {
	return http.StatusOK
}
