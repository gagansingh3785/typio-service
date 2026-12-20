package domain

import (
	"github.com/google/uuid"
)

type Player struct {
	Username  string      `json:"username"`
	Leader    bool        `json:"leader"`
	State     PlayerState `json:"state"`
	Connected bool        `json:"connected"`
	Token     string      `json:"token"`
}

func NewPlayer(username string, leader bool) *Player {
	token := uuid.New().String()
	return &Player{
		Username:  username,
		Leader:    leader,
		State:     PlayerStateNotReady,
		Connected: true,
		Token:     token,
	}
}
