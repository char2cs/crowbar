package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadSetSurface_StoresAKnownSurface(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	require.NoError(t, w.threads.SetSurface(t.Context(), threadID, thread.SurfaceTerminal))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, thread.SurfaceTerminal, record.Surface)
}

func TestThreadSetSurface_Refusals(t *testing.T) {
	for name, tc := range map[string]struct {
		id      string
		surface string
		err     error
	}{
		"unknown surface": {threadID, "voice", thread.ErrUnknownSurface},
		"missing thread":  {"missing", thread.SurfaceChat, thread.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.pending(t, threadID)

			err := w.threads.SetSurface(t.Context(), tc.id, tc.surface)

			require.ErrorIs(t, err, tc.err)
		})
	}
}
