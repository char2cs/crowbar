package budget

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/deadline"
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
	defer budget.armDeadline(ctx, cancel)()
	return budgetFailure(callCtx, call(witabi.OnHostCall(callCtx, meter.enterHost)))
}

func (budget *clockRunner) armDeadline(
	ctx context.Context,
	cancel context.CancelCauseFunc,
) (
	disarm func(),
) {
	at, found := deadline.From(ctx)
	if !found {
		return func() {}
	}
	expiry := budget.clock.AfterFunc(at.Sub(budget.clock.Now()), func() { cancel(context.DeadlineExceeded) })
	return func() { expiry.Stop() }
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
	budgetCause := Expired(cause) || errors.Is(cause, ErrCPUBudget)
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
