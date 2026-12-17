package logring

type Follow interface {
	Live() <-chan Record

	Close()
}
