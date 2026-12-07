package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func killer(
	ctx context.Context,
) func(engine *terminal.Engine, id string) error {
	return func(
		engine *terminal.Engine,
		id string,
	) error {
		return engine.Kill(ctx, id)
	}
}

func terminator(
	ctx context.Context,
) func(engine *terminal.Engine, id string) error {
	return func(
		engine *terminal.Engine,
		id string,
	) error {
		return engine.TerminateGraceful(ctx, id)
	}
}

func TestEngine_EndingASession(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		end  func(engine *terminal.Engine, id string) error
	}{
		{name: "kill", end: killer(ctx)},
		{name: "terminate", end: terminator(ctx)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			id, err := engine.Create(ctx, terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), "")
			require.NoError(t, err)

			require.NoError(t, tt.end(engine, id))

			assert.False(t, engine.SessionExists(ctx, id))
			assert.Empty(t, engine.ListSessionsForSpace(spaceFixtureID))
			require.ErrorIs(t, tt.end(engine, id), terminal.ErrSessionNotFound)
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

	engine.Shutdown()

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

	r.engine.Shutdown()

	select {
	case r.ticks <- r.clock.Now():
		assert.Fail(t, "maintenance still receives ticks after shutdown")
	default:
	}
}

func TestEngine_AttachRestoresSuspendedScreen(t *testing.T) {
	r := newRig(t)
	id := readyShell(t, r, threadOwner(), t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), id, []byte("echo before-suspend\n")))
	awaitScreen(t, r.engine, id, "before-suspend")
	require.Eventually(t, func() bool {
		require.NoError(t, r.engine.Suspend(context.Background(), id))
		return stateOfSession(r.engine, id) == "suspended"
	}, awaitTimeout, pollInterval)
	require.Equal(t, "suspended", r.row(t, id).State)

	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- r.engine.Attach(context.Background(), id, conn, conn) }()
	conn.awaitOutput(t, "before-suspend")

	assert.Equal(t, "active", stateOfSession(r.engine, id))
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
	assert.Equal(t, "detached", r.row(t, id).State)
}
