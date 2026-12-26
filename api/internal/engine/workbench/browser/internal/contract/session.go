package contract

type Session interface {
	Receive(raw []byte)
	Close()
}
