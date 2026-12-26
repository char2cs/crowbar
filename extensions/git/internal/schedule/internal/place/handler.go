package place

type Handler interface {
	ThreadOpened(
		space string,
		thread string,
	) error
	ThreadCreated(
		space string,
		thread string,
	) error
	ThreadMoved(
		space string,
		thread string,
	) error
}
