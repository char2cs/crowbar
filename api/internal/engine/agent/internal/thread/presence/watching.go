package presence

import "sync"

type watching struct {
	threads sync.Map
}

func NewRunning() Running {
	return &watching{}
}

func (r *watching) Begin(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.Swap(threadID, struct{}{})
	return !was
}

func (r *watching) End(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.LoadAndDelete(threadID)
	return was
}

func (r *watching) Is(
	threadID string,
) bool {
	_, running := r.threads.Load(threadID)
	return running
}
