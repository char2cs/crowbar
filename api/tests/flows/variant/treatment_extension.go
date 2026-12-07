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
		return disable(ctx, session, extension)
	}
	return treatment
}

func extOnAfterOffTreatment(
	session Session,
	extension string,
) Treatment {
	treatment := extOffTreatment(session, extension)
	treatment.Settle = func(
		ctx context.Context,
		whenErr error,
	) error {
		if err := session.Extensions.Toggler.Enable(ctx, extension); err != nil {
			return fmt.Errorf("enable %q: %w", extension, err)
		}
		return whenErr
	}
	return treatment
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

func disable(
	ctx context.Context,
	session Session,
	extension string,
) error {
	if err := session.Extensions.Toggler.Disable(ctx, extension); err != nil {
		return fmt.Errorf("disable %q: %w", extension, err)
	}
	return nil
}
