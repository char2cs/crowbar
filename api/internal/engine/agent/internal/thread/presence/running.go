package presence

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Running struct {
	threads sync.Map
}

func NewRunning() *Running {
	return &Running{}
}

func (r *Running) Begin(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.Swap(threadID, struct{}{})
	return !was
}

func (r *Running) End(
	threadID string,
) (
	changed bool,
) {
	_, was := r.threads.LoadAndDelete(threadID)
	return was
}

func (r *Running) Is(
	threadID string,
) bool {
	_, running := r.threads.Load(threadID)
	return running
}

func (r *Running) RequireIdle(
	threadIDs ...string,
) error {
	for _, id := range threadIDs {
		if r.Is(id) {
			return record.ErrBusy
		}
	}
	return nil
}
