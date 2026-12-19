package prepare_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
)

func TestSpawnPrepareRun(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", launch.SpawnInput{
		PromptMessage: "hello", MoveNote: "moved\n",
	})
	require.NoError(t, err)
	require.Equal(t, "moved\nhello", prepared.PromptMessage)
	require.Equal(t, "codex", prepared.Descriptor.ID)
	require.NotEmpty(t, prepared.Site.WorkDir)
	require.Len(t, h.Dirs.Created, 1)
}

func TestSpawnPrepareRunFailuresReleaseTheRunnerDirectory(t *testing.T) {
	tests := []struct {
		name       string
		provider   string
		RequireErr error
		Reaped     int
	}{
		{name: "unknown provider descriptor", provider: "no-such-provider", Reaped: 1},
		{name: "provider disabled", provider: "codex", RequireErr: errors.New("off")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := spawnrunfix.NewSpawnHarness(t)
			h.Providers.RequireErr = tc.RequireErr
			_, err := h.Prepare.Run(context.Background(), "t1", tc.provider, "r1", launch.SpawnInput{})
			require.Error(t, err)
			require.Len(t, h.Dirs.Reaped, tc.Reaped)
		})
	}
}
