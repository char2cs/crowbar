package browser

type Session interface {
	Receive(
		raw []byte,
	)
	Close()
}
