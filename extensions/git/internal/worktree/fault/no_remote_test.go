package fault_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
)

func TestNoRemoteIsStillKnownOnceItIsWrapped(t *testing.T) {
	wrapped := fmt.Errorf("list remote branches: %w", fault.ErrNoRemote)
	requireEqual(t, errors.Is(wrapped, fault.ErrNoRemote), true)
}
