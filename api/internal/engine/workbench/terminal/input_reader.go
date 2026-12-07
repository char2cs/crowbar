package terminal

type InputReader interface {
	ReadMessage() (
		messageType int,
		payload []byte,
		err error,
	)
}
