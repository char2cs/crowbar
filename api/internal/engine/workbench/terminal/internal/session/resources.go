package session

type Resources interface {
	ModelBytes() int64

	SetResponseSink(sink func(p []byte))

	Close()
}
