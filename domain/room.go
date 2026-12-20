package domain

import (
	"encoding/json"
	"time"
)

type Room struct {
	UUID      string          `db:"uuid"`
	Capacity  int             `db:"capacity"`
	Active    bool            `db:"active"`
	Players   json.RawMessage `db:"players"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
	Host      string          `db:"host"`
}

func (r *Room) GetUserByUsername(username string) *Player {
	players := make([]Player, 0)
	err := json.Unmarshal(r.Players, &players)
	if err != nil {
		return nil
	}

	for _, player := range players {
		if player.Username == username {
			return &player
		}
	}
	return nil
}
