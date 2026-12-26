package link

type Loss interface {
	Lose(
		reason string,
	)
	LostReason() string
}
