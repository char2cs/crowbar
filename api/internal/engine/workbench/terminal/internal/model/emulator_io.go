package model

type emulatorIO interface {
	Write(
		p []byte,
	)
	Resize(
		cols int,
		rows int,
	)
	Close()
}
