package answer

type Desk interface {
	Hold(
		prompt Prompt,
	) (
		keep func(),
		withdraw func(),
	)
}
