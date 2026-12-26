package turnstate

import "sync"

type turning struct {
	mu        sync.Mutex
	inflight  bool
	lastEvent string
	lead      string
}

func New() Turn {
	t := &turning{}
	return Turn{Cycle: t, Interrupt: t, Leading: t}
}

func (t *turning) Begin(canonical string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lastEvent = canonical
}

func (t *turning) Hold() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inflight = true
}

func (t *turning) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inflight = false
}

func (t *turning) TakeInterrupted() (
	lastEvent string,
	interrupted bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	lastEvent, interrupted = t.lastEvent, t.inflight
	t.inflight = false
	return lastEvent, interrupted
}

func (t *turning) ArmLead(lead string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lead = lead
}

func (t *turning) Lead() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lead
}

func (t *turning) SpendLead(lead string) {
	if lead == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.lead == lead {
		t.lead = ""
	}
}
