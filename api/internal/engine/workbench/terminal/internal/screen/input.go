package screen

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
