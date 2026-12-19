package stream

type Follow interface {
	Live() <-chan Record

	Close()
}
