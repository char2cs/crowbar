package setter_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadSetSurface_StoresAKnownSurface(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	require.NoError(t, w.Threads.SetSurface(t.Context(), fixture.ThreadID, model.SurfaceTerminal))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, model.SurfaceTerminal, record.Surface)
}

func TestThreadSetSurface_Refusals(t *testing.T) {
	for name, tc := range map[string]struct {
		id      string
		surface string
		err     error
	}{
		"unknown surface": {fixture.ThreadID, "voice", modelrecord.ErrUnknownSurface},
		"missing thread":  {"missing", model.SurfaceChat, modelrecord.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			w := fixture.NewWorld(t)
			w.Pending(t, fixture.ThreadID)

			err := w.Threads.SetSurface(t.Context(), tc.id, tc.surface)

			require.ErrorIs(t, err, tc.err)
		})
	}
}
