package composers

type Players []Player

type Player struct {
	Username string `json:"username"`
	Host     bool   `json:"host"`
}
