package apistate

import "sync"

type Turn struct {
	mu        sync.Mutex
	inflight  bool
	lastEvent string
	lead      string
}

func NewTurn() *Turn { return &Turn{} }

func (t *Turn) Begin(canonical string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lastEvent = canonical
}

func (t *Turn) Hold() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inflight = true
}

func (t *Turn) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inflight = false
}

func (t *Turn) TakeInterrupted() (
	lastEvent string,
	interrupted bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	lastEvent, interrupted = t.lastEvent, t.inflight
	t.inflight = false
	return lastEvent, interrupted
}

func (t *Turn) ArmLead(lead string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lead = lead
}

func (t *Turn) Lead() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lead
}

func (t *Turn) SpendLead(lead string) {
	if lead == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.lead == lead {
		t.lead = ""
	}
}
