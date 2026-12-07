package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func shellRestartTreatment(
	session Session,
	_ string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Between = func(ctx context.Context) error {
		if session.Shell.Restarter == nil {
			return fmt.Errorf("restart shell: %w", ErrNoShell)
		}
		if err := session.Shell.Restarter.Restart(ctx); err != nil {
			return fmt.Errorf("restart shell: %w", err)
		}
		return nil
	}
	return treatment
}

func netDropTreatment(
	session Session,
	_ string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Between = func(ctx context.Context) error {
		if err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultNetDrop}); err != nil {
			return fmt.Errorf("drop network: %w", err)
		}
		return nil
	}
	return treatment
}
