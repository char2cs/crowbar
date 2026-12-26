package notice

type Notice struct {
	Text   string
	Tone   Tone
	Action string
	TurnID string
	Params []Param
	Space  string
}
