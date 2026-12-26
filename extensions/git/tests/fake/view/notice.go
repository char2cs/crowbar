package view

type Notice struct {
	Text   string
	Tone   string
	Action *string
	TurnID *string
	Params []Pair
}
