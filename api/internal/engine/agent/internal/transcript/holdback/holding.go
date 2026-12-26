package holdback

type Holding interface {
	Hold(
		chatID string,
		frame Frame,
	) (
		evicted Frame,
		full bool,
	)
	Claim(
		chatID string,
		scope string,
	) []Frame
}
