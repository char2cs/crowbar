package operation

type Operation interface {
	Identifier() string
	SaveState(state string)
	Progress(
		percent *uint8,
		text string,
	)
	IsCancelled() bool
	Succeed(note string) error
	Fail(reason string) error
}
