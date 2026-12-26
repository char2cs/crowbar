package port

type Events interface {
	Emit(
		name string,
		payload string,
	) error
}
