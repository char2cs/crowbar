package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestThreadSetSurface_ChangesTheSurface(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	require.NoError(t, threads.SetSurface(t.Context(), threadID, model.SurfaceTerminal))
	got, err := threads.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, model.SurfaceTerminal, got.Surface)
}

func TestThreadSetSelection_StoresTheModelAndEffort(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	require.NoError(t, threads.SetSelection(t.Context(), threadID, "opus", "high"))
	got, err := threads.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
}

func TestThreadSetPermissionLevel_StoresAKnownLevel(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	require.NoError(t, threads.SetPermissionLevel(t.Context(), threadID, "ask"))
	got, err := threads.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestThreadSetPermissionLevel_RefusesAnUnknownLevel(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	err = threads.SetPermissionLevel(t.Context(), threadID, "nonsense")

	require.Error(t, err)
}
