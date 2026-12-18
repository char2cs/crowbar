package work

type Operation interface {
	SaveState(state string)
	Succeed() error
	Fail(reason string) error
}
