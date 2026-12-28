package budget

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

const (
	budgetCauseFailure = "%w: %w"
	threadCPUFailure   = "budget: %w: %w"
)

type clockRunner struct {
	clock Clock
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
	if limits.Wall > 0 {
		wall := budget.clock.AfterFunc(limits.Wall, func() { cancel(ErrWallClock) })
		defer wall.Stop()
	}
	return budgetFailure(callCtx, call(witabi.OnHostCall(callCtx, meter.enterHost)))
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
	if !budgetCause && !errors.Is(cause, ErrThreadCPU) {
		return err
	}
	var stopped interface{ StoppedBy(cause error) }
	if errors.As(err, &stopped) {
		stopped.StoppedBy(cause)
		return err
	}
	return fmt.Errorf(budgetCauseFailure, cause, err)
}
