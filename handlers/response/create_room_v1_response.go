package response

import (
	"encoding/json"
	"net/http"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/gagansingh3785/typio-service/handlers/composers"
)

type CreateRoomV1Response struct {
	UUID    string             `json:"uuid"`
	Host    string             `json:"host"`
	Token   string             `json:"token"`
	Active  bool               `json:"active"`
	Players []composers.Player `json:"players"`
}

func NewCreateRoomV1Response(room *domain.Room) *CreateRoomV1Response {
	host := room.GetUserByUsername(room.Host)

	roomPlayers := make([]domain.Player, 0)
	_ = json.Unmarshal(room.Players, &roomPlayers)

	players := make([]composers.Player, 0)
	for _, player := range roomPlayers {
		players = append(players, composers.Player{
			Username: player.Username,
			Host:     player.Username == room.Host,
		})
	}

	return &CreateRoomV1Response{
		UUID:    room.UUID,
		Host:    host.Username,
		Token:   host.Token,
		Active:  room.Active,
		Players: players,
	}
}

func (resp *CreateRoomV1Response) GetStatus() int {
	return http.StatusOK
}
