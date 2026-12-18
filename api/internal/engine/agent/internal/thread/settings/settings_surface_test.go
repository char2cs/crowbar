package settings_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestThreadSetSurface_StoresAKnownSurface(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	require.NoError(t, w.Threads.SetSurface(t.Context(), fixture.ThreadID, threadrecord.SurfaceTerminal))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, threadrecord.SurfaceTerminal, record.Surface)
}

func TestThreadSetSurface_Refusals(t *testing.T) {
	for name, tc := range map[string]struct {
		id      string
		surface string
		err     error
	}{
		"unknown surface": {fixture.ThreadID, "voice", fault.ErrUnknownSurface},
		"missing thread":  {"missing", threadrecord.SurfaceChat, fault.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			w := fixture.NewWorld(t)
			w.Pending(t, fixture.ThreadID)

			err := w.Threads.SetSurface(t.Context(), tc.id, tc.surface)

			require.ErrorIs(t, err, tc.err)
		})
	}
}
