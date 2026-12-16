package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func kill9Treatment(
	session Session,
	step string,
) Treatment {
	treatment := steadyTreatment()
	treatment.After = func(
		ctx context.Context,
		done string,
	) error {
		if done != step {
			return nil
		}
		return killAndRecover(ctx, session, step)
	}
	return treatment
}

func killAndRecover(
	ctx context.Context,
	session Session,
	step string,
) error {
	if err := awaitSupervisor(ctx, session.Shell); err != nil {
		return fmt.Errorf("kill9 after %q: %w", step, err)
	}
	if err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultKill9}); err != nil {
		return fmt.Errorf("kill9 after %q: %w", step, err)
	}
	if err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultRestart}); err != nil {
		return fmt.Errorf("kill9 after %q: restart: %w", step, err)
	}
	return nil
}

func awaitSupervisor(
	ctx context.Context,
	shell Shell,
) error {
	if shell.Supervision == nil {
		return nil
	}
	return shell.Supervision.Settled(ctx)
}

func shutdownTreatment(
	session Session,
	step string,
) Treatment {
	treatment := steadyTreatment()
	treatment.After = func(
		ctx context.Context,
		done string,
	) error {
		if done != step {
			return nil
		}
		return shutDownAndRecover(ctx, session, step)
	}
	return treatment
}

func shutDownAndRecover(
	ctx context.Context,
	session Session,
	step string,
) error {
	if err := awaitSupervisor(ctx, session.Shell); err != nil {
		return fmt.Errorf("shutdown after %q: %w", step, err)
	}
	if err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultRestart}); err != nil {
		return fmt.Errorf("shutdown after %q: restart: %w", step, err)
	}
	return nil
}
