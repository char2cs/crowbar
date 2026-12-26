package eventhost

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const rateWindow = time.Second

type eventsRate struct {
	mu      sync.Mutex
	started time.Time
	count   int
}

func (r *eventsRate) allow(
	now time.Time,
) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if now.Sub(r.started) >= rateWindow {
		r.started = now
		r.count = 0
	}
	if r.count >= ceiling.EmitsPerSecond {
		return false
	}
	r.count++
	return true
}
