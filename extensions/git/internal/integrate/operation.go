package integrate

type Operation interface {
	SaveState(state string)
	Succeed(note string) error
	Fail(reason string) error
}
