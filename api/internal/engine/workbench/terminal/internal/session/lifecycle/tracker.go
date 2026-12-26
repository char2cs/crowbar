package lifecycle

import (
	"errors"
	"sync"
)

var ErrShuttingDown = errors.New("terminal: engine is shutting down")

type Tracker struct {
	births   sync.RWMutex
	mu       sync.Mutex
	n        int
	draining bool
	idle     chan struct{}
}

func (t *Tracker) Admit() error {
	t.births.RLock()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.draining {
		t.births.RUnlock()
		return ErrShuttingDown
	}
	t.n++
	return nil
}

func (t *Tracker) Settle() {
	t.births.RUnlock()
}

func (t *Tracker) Abandon() {
	t.Done()
	t.Settle()
}

func (t *Tracker) Done() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.n--
	if t.n == 0 && t.idle != nil {
		close(t.idle)
		t.idle = nil
	}
}

func (t *Tracker) Drain() <-chan struct{} {
	t.births.Lock()
	defer t.births.Unlock()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.draining = true
	if t.n == 0 {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	if t.idle == nil {
		t.idle = make(chan struct{})
	}
	return t.idle
}
