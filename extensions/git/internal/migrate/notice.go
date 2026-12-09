package migrate

type Notice struct {
	Text   string
	Tone   Tone
	TurnID string
	Params []Param
}
