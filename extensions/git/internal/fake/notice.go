package fake

type Notice struct {
	Text   string
	Tone   string
	Action *string
	TurnID *string
	Params []Pair
}
