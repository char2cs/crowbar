package attachment

type Reader interface {
	ReadMessage() (
		messageType int,
		payload []byte,
		err error,
	)
}
