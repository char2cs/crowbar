package watching

import "sync"

type turns struct {
	mu    sync.Mutex
	given *sync.Cond
	taken map[string]bool
}

func newTurns() (
	t *turns,
) {
	t = &turns{taken: make(map[string]bool)}
	t.given = sync.NewCond(&t.mu)
	return t
}

func (t *turns) take(
	key string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for t.taken[key] {
		t.given.Wait()
	}
	t.taken[key] = true
}

func (t *turns) give(
	key string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.taken, key)
	t.given.Broadcast()
}
