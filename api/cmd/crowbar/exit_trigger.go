//go:build testhooks

package main

import "sync/atomic"

type exitTrigger struct {
	remaining atomic.Int64
	fact      atomic.Pointer[string]
	exit      func()
}

func (t *exitTrigger) observe(
	fact string,
) {
	if want := t.fact.Load(); want != nil && *want == fact {
		t.exit()
		return
	}
	if t.remaining.Load() > 0 && t.remaining.Add(-1) == 0 {
		t.exit()
	}
}

func (t *exitTrigger) arm(
	request exitRequest,
) {
	if request.Commit > 0 {
		t.remaining.Store(request.Commit)
		return
	}
	t.fact.Store(&request.Fact)
}

func (t *exitTrigger) disarm() {
	t.remaining.Store(0)
	t.fact.Store(nil)
}
