package session

type Input interface {
	Write(
		p []byte,
	)

	Resize(
		cols int,
		rows int,
	)

	OnForegroundReset()
}
