package session

type Renderer interface {
	NewScreen(
		cols int,
		rows int,
		scrollbackLines int,
	) (
		Screen,
		Serializer,
	)

	NewEmitter() Emitter

	GridBytes(
		cols int,
		rows int,
	) int64
}
