package logring

type Stream interface {
	Snapshot() Snapshot

	Live() <-chan Record

	Close()
}
