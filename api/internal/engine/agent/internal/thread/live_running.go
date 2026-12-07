package thread

import "sync"

type LiveRunning struct {
	threads sync.Map
}

func NewLiveRunning() *LiveRunning {
	return &LiveRunning{}
}

func (r *LiveRunning) Begin(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.Swap(threadID, struct{}{})
	return !was
}

func (r *LiveRunning) End(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.LoadAndDelete(threadID)
	return was
}

func (r *LiveRunning) Is(
	threadID string,
) bool {
	_, running := r.threads.Load(threadID)
	return running
}

func (r *LiveRunning) RequireIdle(
	threadIDs ...string,
) error {
	for _, id := range threadIDs {
		if r.Is(id) {
			return ErrBusy
		}
	}
	return nil
}
