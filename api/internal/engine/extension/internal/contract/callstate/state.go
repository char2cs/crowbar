package callstate

type State interface {
	prepared() bool

	Release()
}
