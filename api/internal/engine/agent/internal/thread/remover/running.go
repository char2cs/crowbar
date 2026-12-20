package remover

type Running interface {
	Is(
		threadID string,
	) bool
	RequireIdle(
		threadIDs ...string,
	) error
}
