package fault

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

var ErrNoHandler = errors.New("fault: no handler for fault kind")

type faultInjector struct {
	handlers    map[string]Handler
	engineError Armer
}

func NewInjector(
	kill9 Handler,
	restart Handler,
	netDrop Handler,
	corruptLedger Handler,
	engineError Armer,
) Injector {
	return faultInjector{
		handlers: map[string]Handler{
			condition.FaultKill9:         kill9,
			condition.FaultRestart:       restart,
			condition.FaultNetDrop:       netDrop,
			condition.FaultCorruptLedger: corruptLedger,
		},
		engineError: engineError,
	}
}

func (i faultInjector) Inject(
	ctx context.Context,
	fault condition.Fault,
) error {
	if err := fault.Validate(); err != nil {
		return fmt.Errorf("inject: %w", err)
	}
	if fault.Kind == condition.FaultEngineError {
		return i.arm(ctx, fault)
	}
	handler := i.handlers[fault.Kind]
	if handler == nil {
		return fmt.Errorf("inject %q: %w", fault.Kind, ErrNoHandler)
	}
	return handler.Inject(ctx, fault.On)
}

func (i faultInjector) arm(
	ctx context.Context,
	fault condition.Fault,
) error {
	if i.engineError == nil {
		return fmt.Errorf("inject %q: %w", fault.Kind, ErrNoHandler)
	}
	return i.engineError.Arm(ctx, fault)
}
