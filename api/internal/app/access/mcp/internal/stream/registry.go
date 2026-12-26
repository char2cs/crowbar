package stream

type Registry interface {
	Join(
		server string,
	) (
		notices <-chan []byte,
		leave func(),
	)
	Announce(
		server string,
		notice []byte,
	)
}
