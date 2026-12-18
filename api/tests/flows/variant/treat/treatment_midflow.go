package treat

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/look"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func shellRestartTreatment(
	session stage.Session,
	_ string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Between = func(ctx context.Context) error {
		if session.Shell.Restarter == nil {
			return fmt.Errorf("restart shell: %w", desk.ErrNoShell)
		}
		return look.RestoredAfter(ctx, session.Shell.Snapshots, session.Shell.Restarter.Restart)
	}
	return treatment
}

func netDropTreatment(
	session stage.Session,
	_ string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Between = func(ctx context.Context) error {
		if err := session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultNetDrop}); err != nil {
			return fmt.Errorf("drop network: %w", err)
		}
		return nil
	}
	return treatment
}
