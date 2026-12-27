package place

type Handler interface {
	ThreadOpened(
		space string,
		thread string,
	) error
	ThreadPlaced(
		space string,
		thread string,
	) error
}
