package model

type Session interface {
	Receive(raw []byte)
	Close()
}
