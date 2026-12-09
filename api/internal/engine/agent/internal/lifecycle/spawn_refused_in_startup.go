package lifecycle

import "errors"

type spawnRefusedInStartup struct {
	startup error
}

func refuseInStartup() error {
	return spawnRefusedInStartup{startup: ErrProviderExitedDuringStartup}
}

func (r spawnRefusedInStartup) Error() string {
	return ErrSpawnSessionRefused.Error() + ": " + r.startup.Error()
}

func (r spawnRefusedInStartup) Unwrap() error {
	return ErrSpawnSessionRefused
}

func (r spawnRefusedInStartup) Is(
	target error,
) bool {
	return errors.Is(r.startup, target)
}
