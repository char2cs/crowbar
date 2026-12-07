package fault

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrNoHandler = errors.New("fault: no handler for fault kind")

type Injector struct {
	handlers map[string]Handler
}

func NewInjector(
	kill9 Handler,
	restart Handler,
	netDrop Handler,
) Injector {
	return Injector{handlers: map[string]Handler{
		scenario.FaultKill9:   kill9,
		scenario.FaultRestart: restart,
		scenario.FaultNetDrop: netDrop,
	}}
}

func (i Injector) Inject(
	ctx context.Context,
	fault scenario.Fault,
) error {
	if err := fault.Validate(); err != nil {
		return fmt.Errorf("inject: %w", err)
	}
	handler := i.handlers[fault.Kind]
	if handler == nil {
		return fmt.Errorf("inject %q: %w", fault.Kind, ErrNoHandler)
	}
	return handler.Inject(ctx, fault.On)
}
