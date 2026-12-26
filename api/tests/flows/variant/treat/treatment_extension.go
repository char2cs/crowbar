package treat

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const ReinstallStep = "reinstall"

func extOffTreatment(
	session stage.Session,
	extension string,
) Plan {
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		_, err := switchOff(ctx, session, extension)
		return err
	}
	treatment.Refused = refuse.By(extension)
	return treatment
}

func extOnAfterOffTreatment(
	session stage.Session,
	extension string,
) Plan {
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		before, err := switchOff(ctx, session, extension)
		if err != nil {
			return err
		}
		if err = session.Extensions.Toggler.Enable(ctx, extension); err != nil {
			return fmt.Errorf("enable %q: %w", extension, err)
		}
		return refuse.RequireSameTree(ctx, session, before)
	}
	return treatment
}

func switchOff(
	ctx context.Context,
	session stage.Session,
	extension string,
) (
	before []refuse.SpaceTree,
	err error,
) {
	if before, err = refuse.ReadTree(ctx, session); err != nil {
		return nil, fmt.Errorf("read tree before %q went off: %w", extension, err)
	}
	if len(before) == 0 {
		return nil, fmt.Errorf("tree before %q went off: %w", extension, refuse.ErrEmptyTree)
	}
	if err = session.Extensions.Toggler.Disable(ctx, extension); err != nil {
		return nil, fmt.Errorf("disable %q: %w", extension, err)
	}
	if err = refuse.RequireSameTree(ctx, session, before); err != nil {
		return nil, fmt.Errorf("tree while %q is off: %w", extension, err)
	}
	if err = refuse.OpenThreads(ctx, session, before); err != nil {
		return nil, fmt.Errorf("open threads while %q is off: %w", extension, err)
	}
	return before, nil
}

func extCrashTreatment(
	session stage.Session,
	extension string,
) Plan {
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		if err := session.Extensions.Crasher.Crash(ctx, extension); err != nil {
			return fmt.Errorf("crash %q: %w", extension, err)
		}
		return nil
	}
	treatment.Settle = func(
		ctx context.Context,
		whenErr error,
	) error {
		if err := session.Health.WaitHealthy(ctx); err != nil {
			return fmt.Errorf("engine after crash of %q: %w", extension, err)
		}
		return whenErr
	}
	return treatment
}

func extReinstallTreatment(
	session stage.Session,
	extension string,
) Plan {
	treatment := steadyTreatment()
	reinstalled := false
	treatment.After = func(
		ctx context.Context,
		step string,
	) error {
		if step != ReinstallStep {
			return nil
		}
		reinstalled = true
		return reinstall(ctx, session, extension)
	}
	treatment.Settle = func(
		ctx context.Context,
		whenErr error,
	) error {
		if reinstalled {
			return whenErr
		}
		if err := reinstall(ctx, session, extension); err != nil {
			return err
		}
		return whenErr
	}
	return treatment
}

func reinstall(
	ctx context.Context,
	session stage.Session,
	extension string,
) error {
	if err := session.Extensions.Toggler.Disable(ctx, extension); err != nil {
		return fmt.Errorf("disable %q: %w", extension, err)
	}
	if err := session.Extensions.Reinstaller.Uninstall(ctx, extension); err != nil {
		return fmt.Errorf("uninstall %q: %w", extension, err)
	}
	if err := session.Extensions.Reinstaller.Install(ctx, extension); err != nil {
		return fmt.Errorf("install %q: %w", extension, err)
	}
	return nil
}
