package folder

type Events interface {
	Emit(
		name string,
		payload string,
	) error
}
