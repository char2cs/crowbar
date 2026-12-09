package branchout

type Operation interface {
	Succeed() error
	Fail(reason string) error
}
