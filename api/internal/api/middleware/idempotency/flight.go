package idempotency

type flight struct {
	done chan struct{}
}
