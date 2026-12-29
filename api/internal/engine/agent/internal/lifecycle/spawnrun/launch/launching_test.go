package launch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/launch"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

func TestSpawnLauncherRun(t *testing.T) {
	h := launch.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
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
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.Launcher.Run(context.Background(), prepared, assembled)
	require.Error(t, err)
	require.NotEmpty(t, h.Dirs.Reaped)
}

type refusingLedger struct {
	*launch.FakeLedger
}

func (refusingLedger) Append(
	context.Context,
	string,
	...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	return nil, ledger.State{}, errors.New("disk full")
}

type abandonedRunners []string

func (a *abandonedRunners) abandon(
	_ context.Context,
	runnerID string,
	_ environment.Paths,
) {
	*a = append(*a, runnerID)
}

func TestSpawnLauncherRun_AFailureBeforeTheCommandNeverStarted(t *testing.T) {
	h := launch.NewSpawnHarness(t)
	var abandoned abandonedRunners
	launcher := launch.NewLaunch(
		refusingLedger{}, launch.FakePlan{}, h.Fork.Run, h.Recorder.Record, abandoned.abandon, h.Injection, failure.BeforeLaunch,
	)

	_, err := launcher.Run(context.Background(), flow.Prepared{
		ThreadID: "t1", RunnerID: "r1", Launch: delivery.SessionLaunch{Assign: &ledger.Row{}},
	}, flow.Assembled{})

	var notStarted *flow.NotStarted
	require.ErrorAs(t, err, &notStarted)
	require.ErrorContains(t, err, "disk full")
	require.Equal(t, abandonedRunners{"r1"}, abandoned)
	require.Empty(t, h.Terminal.Created)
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
