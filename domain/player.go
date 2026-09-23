package domain

type Player struct {
	Username  string      `json:"username"`
	Leader    bool        `json:"leader"`
	State     PlayerState `json:"state"`
	Connected bool        `json:"connected"`
}

func NewPlayer(username string, leader bool) *Player {
	return &Player{
		Username: username,
		Leader: leader,
		State:  PlayerStateNotReady,
		Connected: true,
	}
}