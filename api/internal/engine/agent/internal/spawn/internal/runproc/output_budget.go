package runproc

import "sync"

type outputBudget struct {
	mu        sync.Mutex
	remaining int
}

func newOutputBudget(
	limit int,
) *outputBudget {
	return &outputBudget{remaining: limit}
}

func (b *outputBudget) consume(
	requested int,
) (
	accepted int,
	exceeded bool,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if requested <= b.remaining {
		b.remaining -= requested
		return requested, false
	}
	accepted = b.remaining
	b.remaining = 0
	return accepted, true
}
