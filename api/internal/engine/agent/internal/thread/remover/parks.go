package remover

type Parks interface {
	Preempt(
		threadID string,
	) (
		release func(),
	)
}
