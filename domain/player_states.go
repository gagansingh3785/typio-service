package domain

type PlayerState string

const (
	PlayerStateReady    PlayerState = "READY"
	PlayerStateNotReady PlayerState = "NOT_READY"
	PlayerStateInGame   PlayerState = "IN_GAME"
)
