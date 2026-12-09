package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestSpawnAssembleRun(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{PromptMessage: "hi"})
	require.NoError(t, err)
	assembled, err := h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.NotNil(t, assembled.Plan)
	require.Equal(t, "gpt", assembled.Selection.Model)
	require.Empty(t, assembled.AttachArgv)
	require.Contains(t, h.injection.recorded, "r1")
	view, ok := h.live.View("t1")
	require.True(t, ok)
	require.Equal(t, "r1", view.Runner.ID)
}

func TestSpawnAssembleRunRefusesASecondLiveRunner(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{})
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.Error(t, err)
	require.NotEmpty(t, h.dirs.reaped)
}

func TestSpawnAssembleRunWarnsWhenAMovedChatNarrowsItsLevel(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{MoveNote: "moved"})
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Contains(t, h.injection.recorded["r1"], "moved")
}
