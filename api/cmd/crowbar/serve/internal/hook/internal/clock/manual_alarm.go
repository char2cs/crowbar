//go:build testhooks

package clock

import (
	"sync"
	"time"
)

type manualAlarm struct {
	now    func() time.Time
	fired  chan struct{}
	guard  sync.Mutex
	at     time.Time
	real   *time.Timer
	closed bool
}

func newManualAlarm(
	now func() time.Time,
) *manualAlarm {
	return &manualAlarm{now: now, fired: make(chan struct{}, 1)}
}

func (a *manualAlarm) Arm(
	at time.Time,
) error {
	a.guard.Lock()
	defer a.guard.Unlock()
	a.stop()
	a.at = at
	a.real = time.AfterFunc(at.Sub(a.now()), a.look)
	a.ringIfDue()
	return nil
}

func (a *manualAlarm) Fired() <-chan struct{} {
	return a.fired
}

func (a *manualAlarm) Close() error {
	a.guard.Lock()
	defer a.guard.Unlock()
	a.closed = true
	a.stop()
	return nil
}

func (a *manualAlarm) look() {
	a.guard.Lock()
	defer a.guard.Unlock()
	a.ringIfDue()
}

func (a *manualAlarm) ringIfDue() {
	waiting := !a.closed && !a.at.IsZero()
	if !waiting || a.at.After(a.now()) {
		return
	}
	a.stop()
	a.at = time.Time{}
	select {
	case a.fired <- struct{}{}:
	default:
	}
}

func (a *manualAlarm) stop() {
	if a.real != nil {
		a.real.Stop()
	}
}
