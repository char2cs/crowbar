package session

type Emitter interface {
	Invalidate()

	Prime(
		screen Screen,
	)

	Emit(
		screen Screen,
	) (
		data []byte,
		needKeyframe bool,
	)
}
