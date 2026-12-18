package treat

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func kill9Treatment(
	session stage.Session,
	step string,
) Treatment {
	return faultTreatment(session, step, "kill9", condition.FaultKill9, condition.FaultRestart)
}

func faultTreatment(
	session stage.Session,
	step string,
	label string,
	kinds ...string,
) Treatment {
	treatment := steadyTreatment()
	treatment.After = func(
		ctx context.Context,
		done string,
	) error {
		if done != step {
			return nil
		}
		return injectAfter(ctx, session, label, step, kinds)
	}
	return treatment
}

func injectAfter(
	ctx context.Context,
	session stage.Session,
	label string,
	step string,
	kinds []string,
) error {
	if err := awaitSupervisor(ctx, session.Shell); err != nil {
		return fmt.Errorf("%s after %q: %w", label, step, err)
	}
	for _, kind := range kinds {
		if err := session.Faults.Inject(ctx, condition.Fault{Kind: kind}); err != nil {
			return fmt.Errorf("%s after %q: %s: %w", label, step, kind, err)
		}
	}
	return nil
}

func awaitSupervisor(
	ctx context.Context,
	shell desk.Shell,
) error {
	if shell.Supervision == nil {
		return nil
	}
	return shell.Supervision.Settled(ctx)
}
