package variant

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func kill9Treatment(
	session Session,
	step string,
) Treatment {
	finished := make(chan error, 1)
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		go func() { finished <- killAndRecover(ctx, session, step) }()
		return nil
	}
	treatment.Settle = func(
		_ context.Context,
		whenErr error,
	) error {
		faultErr := <-finished
		if faultErr == nil && connectionLost(whenErr) {
			return nil
		}
		return errors.Join(whenErr, faultErr)
	}
	return treatment
}

func killAndRecover(
	ctx context.Context,
	session Session,
	step string,
) error {
	kill := scenario.Fault{Kind: scenario.FaultKill9, On: step}
	if err := session.Faults.Inject(ctx, kill); err != nil {
		return fmt.Errorf("kill9 at %q: %w", step, err)
	}
	if err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultRestart}); err != nil {
		return fmt.Errorf("kill9 at %q: restart: %w", step, err)
	}
	if err := session.Link.Reopen(ctx); err != nil {
		return fmt.Errorf("kill9 at %q: reopen: %w", step, err)
	}
	return nil
}
