package migration

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/migration/destination"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/world"
)

func ReadWorld(
	t *testing.T,
	h home.Home,
) (
	w world.World,
) {
	t.Helper()
	w, err := world.Read(t.Context(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, w.Close()) })
	return w
}

func sessionsOf(
	r *destination.Recorder,
) world.Sessions {
	return world.Sessions{
		Space:     destination.SpaceSession{Recorder: r},
		Folder:    r,
		Pending:   r,
		Thread:    r,
		Drop:      r,
		Terminals: r,
		Handoff:   r,
		Moves:     r,
		Clock:     destination.FixedClock{At: time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)},
	}
}
