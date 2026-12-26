package browser

type Peer interface {
	Send(
		frame []byte,
	) error
}
