package wacogo

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type budgetMeter struct {
	clock   BudgetClock
	cpu     ThreadCPU
	limit   time.Duration
	cancel  context.CancelCauseFunc
	timer   BudgetTimer
	mu      sync.Mutex
	spent   time.Duration
	since   time.Duration
	pauses  int
	stopped bool
}

func newBudgetMeter(
	clock BudgetClock,
	cpu ThreadCPU,
	limit time.Duration,
	cancel context.CancelCauseFunc,
) (
	meter *budgetMeter,
	err error,
) {
	since, err := cpu.Used()
	if err != nil {
		return nil, err
	}
	meter = &budgetMeter{clock: clock, cpu: cpu, limit: limit, cancel: cancel, since: since}
	if limit > 0 {
		meter.timer = clock.AfterFunc(limit, meter.check)
	}
	return meter, nil
}

func (meter *budgetMeter) pause() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	meter.pauses++
	if meter.pauses > 1 || meter.stopped {
		return
	}
	used, ok := meter.read()
	if !ok {
		return
	}
	meter.spent += used - meter.since
	meter.disarm()
}

func (meter *budgetMeter) resume() {
	meter.mu.Lock()
	defer meter.mu.Unlock()
	meter.pauses--
	if meter.pauses > 0 || meter.stopped {
		return
	}
	used, ok := meter.read()
	if !ok {
		return
	}
	meter.since = used
	meter.arm(meter.limit - meter.spent)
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
	used, ok := meter.read()
	if !ok {
		return
	}
	left := meter.limit - meter.spent - (used - meter.since)
	if left <= 0 {
		meter.cancel(ErrCpuBudget)
		return
	}
	meter.arm(left)
}

func (meter *budgetMeter) read() (used time.Duration, ok bool) {
	used, err := meter.cpu.Used()
	if err == nil {
		return used, true
	}
	meter.stopped = true
	meter.disarm()
	meter.cancel(fmt.Errorf("%w: %w", ErrThreadCPU, err))
	return 0, false
}

func (meter *budgetMeter) arm(left time.Duration) {
	if meter.timer == nil {
		return
	}
	meter.timer.Reset(left)
}

func (meter *budgetMeter) disarm() {
	if meter.timer == nil {
		return
	}
	meter.timer.Stop()
}
