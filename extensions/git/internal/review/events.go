package review

type Events interface {
	Emit(
		name string,
		payload string,
	) error
}
