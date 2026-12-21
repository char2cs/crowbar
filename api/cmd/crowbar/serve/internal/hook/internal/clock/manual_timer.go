//go:build testhooks

package clock

import "time"

type manualTimer struct {
	clock    *manualClock
	fire     func()
	real     *time.Timer
	deadline time.Time
}

func (t *manualTimer) arm(
	delay time.Duration,
) {
	t.clock.guard.Lock()
	defer t.clock.guard.Unlock()
	t.deadline = t.clock.virtualNow().Add(delay)
	t.real = time.AfterFunc(delay, t.expire)
	t.clock.timers[t] = struct{}{}
}

func (t *manualTimer) claim() (
	wasActive bool,
) {
	t.clock.guard.Lock()
	defer t.clock.guard.Unlock()
	_, wasActive = t.clock.timers[t]
	delete(t.clock.timers, t)
	t.real.Stop()
	return wasActive
}

func (t *manualTimer) expire() {
	if t.claim() {
		t.fire()
	}
}

func (t *manualTimer) Stop() (
	wasActive bool,
) {
	return t.claim()
}

func (t *manualTimer) Reset(
	delay time.Duration,
) (
	wasActive bool,
) {
	wasActive = t.claim()
	t.arm(delay)
	return wasActive
}
