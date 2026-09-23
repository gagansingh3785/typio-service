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
}
