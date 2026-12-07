package wacogo

import (
	"context"
	"sync"
	"time"
)

type budgetMeter struct {
	clock   BudgetClock
	limit   time.Duration
	cancel  context.CancelCauseFunc
	timer   BudgetTimer
	mu      sync.Mutex
	spent   time.Duration
	since   time.Time
	pauses  int
	stopped bool
}

func newBudgetMeter(
	clock BudgetClock,
	limit time.Duration,
	cancel context.CancelCauseFunc,
) (
	meter *budgetMeter,
) {
	meter = &budgetMeter{clock: clock, limit: limit, cancel: cancel, since: clock.Now()}
	if limit > 0 {
		meter.timer = clock.AfterFunc(limit, meter.check)
	}
	return meter
}

func (meter *budgetMeter) pause() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	meter.pauses++
	if meter.pauses > 1 || meter.stopped {
		return
	}
	meter.spent += meter.clock.Now().Sub(meter.since)
	meter.disarm()
}

func (meter *budgetMeter) resume() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	meter.pauses--
	if meter.pauses > 0 || meter.stopped {
		return
	}
	meter.since = meter.clock.Now()
	meter.arm()
}

func (meter *budgetMeter) stop() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	meter.stopped = true
	meter.disarm()
}

func (meter *budgetMeter) check() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	if meter.stopped || meter.pauses > 0 {
		return
	}
	if meter.remaining() <= 0 {
		meter.cancel(ErrCpuBudget)
		return
	}
	meter.arm()
}

func (meter *budgetMeter) remaining() (left time.Duration) {
	return meter.limit - meter.spent - meter.clock.Now().Sub(meter.since)
}

func (meter *budgetMeter) arm() {
	if meter.timer == nil {
		return
	}
	meter.timer.Reset(meter.remaining())
}

func (meter *budgetMeter) disarm() {
	if meter.timer == nil {
		return
	}
	meter.timer.Stop()
}
