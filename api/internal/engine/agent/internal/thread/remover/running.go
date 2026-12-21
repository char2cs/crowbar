package remover

type Running interface {
	Is(
		threadID string,
	) bool
}
