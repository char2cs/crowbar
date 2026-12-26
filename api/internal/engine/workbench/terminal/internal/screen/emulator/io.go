package emulator

type IO interface {
	Write(
		p []byte,
	)
	Resize(
		cols int,
		rows int,
	)
	Close()
}
