package registry

type Conn interface {
	Detach()
	Retire() error
}
