package model

type Peer interface {
	Send(frame []byte) error
}
