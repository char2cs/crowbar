package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func kill(
	ctx context.Context,
	engine *terminal.Engine,
	id string,
) error {
	return engine.Kill(ctx, id)
}

func terminate(
	ctx context.Context,
	engine *terminal.Engine,
	id string,
) error {
	return engine.TerminateGraceful(ctx, id)
}

func TestEngine_EndingASession(t *testing.T) {
	tests := []struct {
		name string
		end  func(ctx context.Context, engine *terminal.Engine, id string) error
	}{
		{name: "kill", end: kill},
		{name: "terminate", end: terminate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
			require.NoError(t, err)

			require.NoError(t, tt.end(context.Background(), engine, id))

			assert.False(t, engine.SessionExists(context.Background(), id))
			assert.Empty(t, engine.ListSessionsForSpace(spaceFixtureID))
			require.ErrorIs(t, tt.end(context.Background(), engine, id), terminal.ErrSessionNotFound)
		})
	}
}

func TestEngine_KillReportsExitToCommandOwner(t *testing.T) {
	engine := newEngine(t)
	reports := make(chan exitReport, 1)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	require.NoError(t, engine.Kill(context.Background(), id))

	<-reports
}

func TestEngine_SuspendIgnoresCommandSessions(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.NoError(t, engine.Suspend(context.Background(), id))

	state, _ := engine.StateOf(id)
	assert.Equal(t, "detached", state)
}

func TestEngine_SuspendUnknownSessionIsNoOp(t *testing.T) {
	engine := newEngine(t)

	require.NoError(t, engine.Suspend(context.Background(), "missing"))
}

func TestEngine_KillRemovesSuspendedSession(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		require.NoError(t, engine.Suspend(context.Background(), id))
		state, _ := engine.StateOf(id)
		return state == "suspended"
	}, awaitTimeout, pollInterval)

	require.NoError(t, engine.Kill(context.Background(), id))

	assert.False(t, engine.SessionExists(context.Background(), id))
}

func TestEngine_ShutdownEndsEverySession(t *testing.T) {
	engine := newEngine(t)
	ctx := context.Background()
	_, err := engine.Create(ctx, terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
	require.NoError(t, err)
	reports := make(chan exitReport, 1)
	_, err = engine.CreateCommand(
		ctx, spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)

	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
	assert.Len(t, reports, 1)
}

func stateOfSession(
	engine *terminal.Engine,
	id string,
) string {
	state, _ := engine.StateOf(id)
	return state
}

func TestEngine_MaintenanceFlushesLiveScreens(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	require.Nil(t, r.row(t, id))

	r.maintain()

	row := r.row(t, id)
	require.NotNil(t, row)
	assert.Equal(t, "detached", row.State)
	assert.True(t, r.hasScrollback(threadOwner(), id))
}

func TestEngine_MaintenanceSuspendsOldestIdleBeyondSoftLimit(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 2
	r := newRigLimited(t, limits)
	crowded := make([]string, 4)
	for i := range crowded {
		crowded[i] = readyShell(t, r, threadOwner(), t.TempDir())
		touch(t, r, crowded[i])
	}
	other := readyShell(t, r, terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-2"}, t.TempDir())

	r.maintain()

	assert.Equal(t, "suspended", stateOfSession(r.engine, crowded[0]))
	assert.Equal(t, "suspended", stateOfSession(r.engine, crowded[1]))
	assert.Equal(t, "detached", stateOfSession(r.engine, crowded[2]))
	assert.Equal(t, "detached", stateOfSession(r.engine, crowded[3]))
	assert.Equal(t, "detached", stateOfSession(r.engine, other))
	assert.Equal(t, "suspended", r.row(t, crowded[0]).State)
}

func TestEngine_MaintenanceNeverSuspendsRunningSessionsAtSoftLimit(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 1
	r := newRigLimited(t, limits)
	running := runningShell(t, r, threadOwner())
	touch(t, r, running)
	idle := readyShell(t, r, threadOwner(), t.TempDir())
	touch(t, r, idle)

	r.maintain()

	assert.Equal(t, "suspended", stateOfSession(r.engine, idle))
	assert.Equal(t, "detached", stateOfSession(r.engine, running))
}

func TestEngine_MaintenanceForceSuspendsBeyondTheSessionCeiling(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.MaxSessions = 1
	r := newRigLimited(t, limits)
	oldest := runningShell(t, r, threadOwner())
	touch(t, r, oldest)
	newest := runningShell(t, r, threadOwner())
	touch(t, r, newest)

	r.maintain()

	assert.False(t, r.engine.SessionExists(context.Background(), oldest))
	assert.Nil(t, r.row(t, oldest))
	assert.Equal(t, "suspended", stateOfSession(r.engine, newest))
	saved, err := os.ReadFile(r.scrollbackPath(threadOwner(), newest))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "suspended to free resources")
}

func TestEngine_MaintenanceNeverSuspendsCommandSessions(t *testing.T) {
	limits := terminal.DefaultLimits()
	limits.SoftPerOwner = 0
	limits.MaxSessions = 1
	r := newRigLimited(t, limits)
	ids := make([]string, 2)
	for i := range ids {
		id, err := r.engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
		require.NoError(t, err)
		ids[i] = id
	}

	r.maintain()

	for _, id := range ids {
		assert.Equal(t, "detached", stateOfSession(r.engine, id))
		assert.Nil(t, r.row(t, id))
	}
}

func TestEngine_ShutdownStopsMaintenance(t *testing.T) {
	r := newRig(t)

	r.engine.Shutdown(context.Background())

	select {
	case r.ticks <- r.clock.Now():
		assert.Fail(t, "maintenance still receives ticks after shutdown")
	default:
	}
}

func TestEngine_ShutdownPersistsShellsAndDropsCommands(t *testing.T) {
	r := newRig(t)
	shell := readyShell(t, r, threadOwner(), t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), shell, []byte("echo parked-marker\n")))
	awaitScreen(t, r.engine, shell, "parked-marker")
	command, err := r.engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
	require.NoError(t, err)

	r.engine.Shutdown(context.Background())

	row := r.row(t, shell)
	require.NotNil(t, row)
	assert.Equal(t, "suspended", row.State)
	assert.Equal(t, threadOwner().ThreadID, row.ThreadID)
	saved, readErr := os.ReadFile(r.scrollbackPath(threadOwner(), shell))
	require.NoError(t, readErr)
	assert.Contains(t, string(saved), "parked-marker")
	assert.Nil(t, r.row(t, command))
	assert.False(t, r.hasScrollback(spaceOwner(), command))
}

func TestEngine_ShutdownRefusesNewSessions(t *testing.T) {
	tests := []struct {
		name   string
		create func(engine *terminal.Engine) error
	}{
		{
			name: "shell",
			create: func(engine *terminal.Engine) error {
				_, err := engine.Create(context.Background(), spaceOwner(), t.TempDir(), "")
				return err
			},
		},
		{
			name: "command",
			create: func(engine *terminal.Engine) error {
				_, err := engine.CreateCommand(context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(), nil)
				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			engine.Shutdown(context.Background())

			require.ErrorIs(t, tt.create(engine), terminal.ErrShuttingDown)
			assert.Empty(t, engine.ListSessions())
		})
	}
}

func TestEngine_ShutdownWaitsForEveryReaper(t *testing.T) {
	engine := newEngine(t)
	exited := make(chan struct{})
	_, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		closeOnExit(exited),
	)
	require.NoError(t, err)

	engine.Shutdown(context.Background())

	select {
	case <-exited:
	default:
		assert.Fail(t, "shutdown returned before the exit callback ran")
	}
}

func TestEngine_ShutdownIsRepeatable(t *testing.T) {
	engine := newEngine(t)

	engine.Shutdown(context.Background())
	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
}

func threadOwner() terminal.Owner {
	return terminal.Owner{SpaceID: spaceFixtureID, ThreadID: "thread-1"}
}

func spaceOwner() terminal.Owner {
	return terminal.Owner{SpaceID: spaceFixtureID}
}

func endByKill(
	t *testing.T,
	r *rig,
	id string,
) {
	t.Helper()
	require.NoError(t, r.engine.Kill(context.Background(), id))
}

func endByShellExit(
	t *testing.T,
	r *rig,
	id string,
) {
	t.Helper()
	require.NoError(t, r.engine.Write(context.Background(), id, []byte("exit\n")))
	require.Eventually(t, func() bool {
		return !r.engine.SessionExists(context.Background(), id)
	}, awaitTimeout, pollInterval)
}

func endByKillForThread(
	t *testing.T,
	r *rig,
	_ string,
) {
	t.Helper()
	r.engine.KillForThread(context.Background(), threadOwner().ThreadID)
}

func TestEngine_EndedSessionsDiscardTheirPersistedState(t *testing.T) {
	tests := []struct {
		name string
		end  func(t *testing.T, r *rig, id string)
	}{
		{name: "kill", end: endByKill},
		{name: "shell exit", end: endByShellExit},
		{name: "kill for thread", end: endByKillForThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			id := readyShell(t, r, threadOwner(), t.TempDir())
			touch(t, r, id)
			require.NotNil(t, r.row(t, id))
			require.True(t, r.hasScrollback(threadOwner(), id))

			tt.end(t, r, id)

			assert.Nil(t, r.row(t, id))
			assert.False(t, r.hasScrollback(threadOwner(), id))
		})
	}
}

func TestEngine_StoreFailuresDoNotStopSessions(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	r.rows.fail()

	touch(t, r, id)

	assert.True(t, r.engine.SessionLive(context.Background(), id))
	require.NoError(t, r.engine.Kill(context.Background(), id))
	assert.False(t, r.engine.SessionExists(context.Background(), id))
}
