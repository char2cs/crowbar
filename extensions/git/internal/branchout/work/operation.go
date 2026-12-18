package work

type Operation interface {
	Succeed() error
	Fail(reason string) error
}
