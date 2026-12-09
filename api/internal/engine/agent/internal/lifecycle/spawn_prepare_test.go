package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestSpawnPrepareRun(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{
		PromptMessage: "hello", MoveNote: "moved\n",
	})
	require.NoError(t, err)
	require.Equal(t, "moved\nhello", prepared.PromptMessage)
	require.Equal(t, "codex", prepared.Descriptor.ID)
	require.NotEmpty(t, prepared.Site.WorkDir)
	require.Len(t, h.dirs.created, 1)
}

func TestSpawnPrepareRunFailuresReleaseTheRunnerDirectory(t *testing.T) {
	tests := []struct {
		name       string
		provider   string
		requireErr error
		reaped     int
	}{
		{name: "unknown provider descriptor", provider: "no-such-provider", reaped: 1},
		{name: "provider disabled", provider: "codex", requireErr: errors.New("off")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSpawnHarness(t)
			h.providers.requireErr = tc.requireErr
			_, err := h.prepare.Run(context.Background(), "t1", tc.provider, "r1", lifecycle.SpawnInput{})
			require.Error(t, err)
			require.Len(t, h.dirs.reaped, tc.reaped)
		})
	}
}
