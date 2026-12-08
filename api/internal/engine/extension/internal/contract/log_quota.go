package contract

import (
	"sync"
	"sync/atomic"
	"time"
)

const (
	logQuotaBytes  = 1 << 20
	logQuotaWindow = time.Minute
)

type logQuota struct {
	mu      sync.Mutex
	started time.Time
	used    int
	dropped atomic.Uint64
}

func (q *logQuota) admit(
	now time.Time,
	size int,
) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if now.Sub(q.started) >= logQuotaWindow {
		q.started = now
		q.used = 0
	}
	if q.used+size > logQuotaBytes {
		q.dropped.Add(1)
		return false
	}
	q.used += size
	return true
}
