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
) Plan {
	treatment := steadyTreatment()
	restarted := false
	treatment.Between = func(
		ctx context.Context,
		done int,
		total int,
	) (
		err error,
	) {
		if restarted || done < total/halves {
			return nil
		}
		if session.Shell.Restarter == nil {
			return fmt.Errorf("restart shell: %w", desk.ErrNoShell)
		}
		if done == total {
			return look.RestartOnceUncovered(ctx, session.Shell)
		}
		restarted, err = look.RestartIfUncovered(ctx, session.Shell)
		return err
	}
	return treatment
}

func netDropTreatment(
	session stage.Session,
	_ string,
) Plan {
	treatment := steadyTreatment()
	treatment.Between = func(
		ctx context.Context,
		done int,
		total int,
	) error {
		if done != total/halves {
			return nil
		}
		if err := session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultNetDrop}); err != nil {
			return fmt.Errorf("drop network: %w", err)
		}
		return nil
	}
	return treatment
}
