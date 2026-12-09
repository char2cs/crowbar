package branchout

type Notice struct {
	Text   string
	Tone   Tone
	Action string
	TurnID string
	Params []Param
}
