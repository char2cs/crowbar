package logring

type Backlog interface {
	Replay() []Record

	Seq() uint64

	Reset() bool
}
