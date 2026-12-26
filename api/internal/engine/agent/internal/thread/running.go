package thread

type Running interface {
	Is(
		threadID string,
	) bool
}
