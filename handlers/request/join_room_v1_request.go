package request

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/utils"
	"github.com/gorilla/mux"
)

type JoinRoomV1Request struct {
	// Path parameters
	RoomID   string `json:"-"`

	// Query parameters

	// Body parameters
	Username string `json:"username"`
	Token    string `json:"token"`
}

func NewJoinRoomV1Request(ctx context.Context, r *http.Request) (*JoinRoomV1Request, error) {
	roomId := mux.Vars(r)["roomId"]
	body := r.Body
	defer body.Close()

	decoder := json.NewDecoder(body)
	var request JoinRoomV1Request
	err := decoder.Decode(&request)
	if err != nil {
		return nil, err
	}

	request.RoomID = roomId

	return &request, nil
}

func (r *JoinRoomV1Request) Validate() error {
	if utils.IsZero(strings.TrimSpace(r.RoomID)) {
		return svcerrors.BadRequestError("room id is required")
	}
	if utils.IsZero(strings.TrimSpace(r.Username)) {
		return svcerrors.BadRequestError("username is required")
	}
	return nil
}
