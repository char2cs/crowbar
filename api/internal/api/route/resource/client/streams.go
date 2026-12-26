package client

type Streams interface {
	Disconnect(
		clientID string,
	)
}
