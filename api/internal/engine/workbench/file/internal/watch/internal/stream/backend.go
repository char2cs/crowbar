package stream

type Backend interface {
	Events() <-chan Event
	Errors() <-chan error
	Close() error
}
