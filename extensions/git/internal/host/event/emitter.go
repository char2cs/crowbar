package event

type Emitter interface {
	Emit(
		name string,
		payload string,
	) error
}
