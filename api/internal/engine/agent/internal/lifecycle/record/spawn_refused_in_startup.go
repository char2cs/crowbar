package record

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type spawnRefusedInStartup struct {
	startup error
}

func refuseInStartup() error {
	return spawnRefusedInStartup{startup: supplier.ErrProviderExitedDuringStartup}
}

func (r spawnRefusedInStartup) Error() string {
	return supplier.ErrSessionRefused.Error() + ": " + r.startup.Error()
}

func (r spawnRefusedInStartup) Unwrap() error {
	return supplier.ErrSessionRefused
}

func (r spawnRefusedInStartup) Is(
	target error,
) bool {
	return errors.Is(r.startup, target)
}
