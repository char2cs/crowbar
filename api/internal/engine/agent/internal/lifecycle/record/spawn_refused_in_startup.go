package record

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

type spawnRefusedInStartup struct {
	startup error
}

func refuseInStartup() error {
	return spawnRefusedInStartup{startup: spawnport.ErrProviderExitedDuringStartup}
}

func (r spawnRefusedInStartup) Error() string {
	return spawnport.ErrSpawnSessionRefused.Error() + ": " + r.startup.Error()
}

func (r spawnRefusedInStartup) Unwrap() error {
	return spawnport.ErrSpawnSessionRefused
}

func (r spawnRefusedInStartup) Is(
	target error,
) bool {
	return errors.Is(r.startup, target)
}
