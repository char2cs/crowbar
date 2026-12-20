package budget

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/wrap"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	budgetCauseFailure = "%w: %w"
	threadCPUFailure   = "budget: %w: %w"
)

var ErrWallClock = errors.New("wall clock limit exceeded")

var ErrThreadCPU = errors.New("thread cpu clock unavailable")

type Runner interface {
	Run(
		ctx context.Context,
		limits Limits,
		call func(ctx context.Context) error,
	) (
		err error,
	)
	Suspend(name string) (resume func())
	Wrap(imports wit.Imports) (wrapped wit.Imports)
}

type clockRunner struct {
	clock   Clock
	mu      sync.Mutex
	current *budgetMeter
}

func New(clock Clock) (runner Runner) {
	return &clockRunner{clock: clock}
}

func (budget *clockRunner) Run(
	ctx context.Context,
	limits Limits,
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
		return fmt.Errorf(threadCPUFailure, ErrThreadCPU, err)
	}
	meter, err := newBudgetMeter(budget.clock, cpu, limits.CPU, cancel)
	if err != nil {
		return fmt.Errorf(threadCPUFailure, ErrThreadCPU, err)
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

func (budget *clockRunner) Suspend(name string) (resume func()) {
	if !block.Is(name) {
		return func() {}
	}
	meter := budget.attached()
	if meter == nil {
		return func() {}
	}
	meter.pause()
	return meter.resume
}

func (budget *clockRunner) Wrap(imports wit.Imports) (wrapped wit.Imports) {
	return wrap.Imports(imports, budget)
}

func (budget *clockRunner) attach(meter *budgetMeter) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.current = meter
}

func (budget *clockRunner) attached() (meter *budgetMeter) {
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
	budgetCause := errors.Is(cause, ErrCPUBudget) || errors.Is(cause, ErrWallClock)
	if budgetCause || errors.Is(cause, ErrThreadCPU) {
		return fmt.Errorf(budgetCauseFailure, cause, err)
	}
	return err
}
