package launch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/launch"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

func TestSpawnLauncherRun(t *testing.T) {
	h := launch.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", spawnstep.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	runnerID, err := h.Launcher.Run(context.Background(), prepared, assembled)
	require.NoError(t, err)
	require.Equal(t, "r1", runnerID)
	require.Contains(t, h.Store.Kinds(), ledger.KindRunnerStarted)
}

func TestSpawnLauncherRunTerminalFailure(t *testing.T) {
	h := launch.NewSpawnHarness(t)
	h.Terminal.CreateErr = errors.New("x")
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", spawnstep.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.Launcher.Run(context.Background(), prepared, assembled)
	require.Error(t, err)
	require.NotEmpty(t, h.Dirs.Reaped)
}

func TestSpawnLaunchBind(t *testing.T) {
	d := launch.ShippedDescriptor(t, "claude")
	sessionLaunch, err := prepare.PlanLaunch(ledger.State{}, d)
	require.NoError(t, err)
	store := launch.NewFakeLedger()
	require.NoError(t, launch.BindLaunch(context.Background(), sessionLaunch, store, "t1"))
	require.NoError(t, launch.BindHandingRecord(context.Background(), sessionLaunch, store, "t1"))
	require.Equal(t, sessionLaunch.Assign != nil, len(store.Kinds()) > 0)
}
