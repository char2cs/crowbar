package wacogo

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
)

const budgetCauseFailure = "%w: %w"

type Budget struct {
	clock   BudgetClock
	mu      sync.Mutex
	current *budgetMeter
}

func NewBudget(clock BudgetClock) (budget *Budget) {
	return &Budget{clock: clock}
}

func (budget *Budget) Run(
	ctx context.Context,
	limits BudgetLimits,
	call func(ctx context.Context) error,
) (
	err error,
) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	callCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	cpu, err := budget.clock.ThreadCPU()
	if err != nil {
		return fmt.Errorf("budget: %w: %w", ErrThreadCPU, err)
	}
	meter, err := newBudgetMeter(budget.clock, cpu, limits.CPU, cancel)
	if err != nil {
		return fmt.Errorf("budget: %w: %w", ErrThreadCPU, err)
	}
	defer meter.stop()
	budget.attach(meter)
	defer budget.attach(nil)
	if limits.Wall > 0 {
		wall := budget.clock.AfterFunc(limits.Wall, func() { cancel(ErrWallClock) })
		defer wall.Stop()
	}
	return budgetFailure(callCtx, call(callCtx))
}

func (budget *Budget) Suspend(name string) (resume func()) {
	if !isBlockingImport(name) {
		return func() {}
	}
	meter := budget.attached()
	if meter == nil {
		return func() {}
	}
	meter.pause()
	return meter.resume
}

func (budget *Budget) attach(meter *budgetMeter) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.current = meter
}

func (budget *Budget) attached() (meter *budgetMeter) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	return budget.current
}

func budgetFailure(
	ctx context.Context,
	err error,
) (
	failure error,
) {
	if err == nil {
		return nil
	}
	cause := context.Cause(ctx)
	budgetCause := errors.Is(cause, ErrCpuBudget) || errors.Is(cause, ErrWallClock)
	if budgetCause || errors.Is(cause, ErrThreadCPU) {
		return fmt.Errorf(budgetCauseFailure, cause, err)
	}
	return err
}
