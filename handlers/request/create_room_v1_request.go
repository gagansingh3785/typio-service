package request

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gagansingh3785/typio-service/constants"
	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/utils"
)

type CreateRoomV1Request struct {
	Host string `json:"host"`
}

func NewCreateRoomV1Request(ctx context.Context, r *http.Request) (*CreateRoomV1Request, error) {
	request := &CreateRoomV1Request{}
	if err := json.NewDecoder(r.Body).Decode(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (r *CreateRoomV1Request) Validate() error {
	if utils.IsZero(strings.TrimSpace(r.Host)) {
		return svcerrors.BadRequestError("host is required")
	}
	return nil
}

func (r *CreateRoomV1Request) ToDomain() domain.Room {
	player := domain.NewPlayer(r.Host, true)
	players := []domain.Player{*player}
	playersJSON, _ := json.Marshal(players)
	return domain.Room{
		Capacity: constants.RoomCapacity,
		Active:   true,
		Players:  playersJSON,
		Host:     r.Host,
	}
}
