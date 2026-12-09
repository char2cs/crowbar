package lifecycle

import "errors"

type refusedInStartup struct {
	startup error
}

func refuseInStartup() error {
	return refusedInStartup{startup: ErrProviderExitedDuringStartup}
}

func (r refusedInStartup) Error() string {
	return ErrSpawnSessionRefused.Error() + ": " + r.startup.Error()
}

func (r refusedInStartup) Unwrap() error {
	return ErrSpawnSessionRefused
}

func (r refusedInStartup) Is(
	target error,
) bool {
	return errors.Is(r.startup, target)
}
