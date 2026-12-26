package contract

type Peer interface {
	Send(frame []byte) error
}
