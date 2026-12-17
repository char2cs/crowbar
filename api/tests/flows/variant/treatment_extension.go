package variant

import (
	"context"
	"fmt"
)

func extOffTreatment(
	session Session,
	extension string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		_, err := switchOff(ctx, session, extension)
		return err
	}
	treatment.Refused = refusedBy(extension)
	return treatment
}

func extOnAfterOffTreatment(
	session Session,
	extension string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Prepare = func(ctx context.Context) error {
		before, err := switchOff(ctx, session, extension)
		if err != nil {
			return err
		}
		if err = session.Extensions.Toggler.Enable(ctx, extension); err != nil {
			return fmt.Errorf("enable %q: %w", extension, err)
		}
		return requireSameTree(ctx, session, before)
	}
	return treatment
}

func switchOff(
	ctx context.Context,
	session Session,
	extension string,
) (
	before []spaceTree,
	err error,
) {
	if before, err = readTree(ctx, session); err != nil {
		return nil, fmt.Errorf("read tree before %q went off: %w", extension, err)
	}
	if len(before) == 0 {
		return nil, fmt.Errorf("tree before %q went off: %w", extension, ErrEmptyTree)
	}
	if err = session.Extensions.Toggler.Disable(ctx, extension); err != nil {
		return nil, fmt.Errorf("disable %q: %w", extension, err)
	}
	if err = requireSameTree(ctx, session, before); err != nil {
		return nil, fmt.Errorf("tree while %q is off: %w", extension, err)
	}
	if err = openThreads(ctx, session, before); err != nil {
		return nil, fmt.Errorf("open threads while %q is off: %w", extension, err)
	}
	return before, nil
}

func extCrashTreatment(
	session Session,
	extension string,
) Treatment {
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
	session Session,
	extension string,
) Treatment {
	treatment := steadyTreatment()
	treatment.Settle = func(
		ctx context.Context,
		whenErr error,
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
		return whenErr
	}
	return treatment
}
