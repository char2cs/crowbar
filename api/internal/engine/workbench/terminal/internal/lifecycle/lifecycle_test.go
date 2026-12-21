package lifecycle_test

import (
	"context"
	"errors"
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

const (
	awaitTimeout = 20 * time.Second
	pollInterval = 10 * time.Millisecond
)

type memStore struct {
	rows map[string]sessionrow.Row
}

func (s *memStore) Save(
	_ context.Context,
	row sessionrow.Row,
) error {
	s.rows[row.ID] = row
	return nil
}

func (s *memStore) Delete(
	_ context.Context,
	id string,
) error {
	delete(s.rows, id)
	return nil
}

func (s *memStore) List(
	_ context.Context,
) (
	[]sessionrow.Row,
	error,
) {
	return nil, errors.New("unused")
}

type rig struct {
	reg   *registry.Registry
	reaps *reap.Tracker
	store *memStore
	life  *lifecycle.Lifecycle
}

func newRig(
	t *testing.T,
) *rig {
	t.Helper()
	store := &memStore{rows: map[string]sessionrow.Row{}}
	reaps := &reap.Tracker{}
	reg := registry.New()
	persister := persist.New(store, t.TempDir(), time.Now)
	return &rig{reg: reg, reaps: reaps, store: store, life: lifecycle.New(reg, persister, reaps, time.Now)}
}

func spaceOwner() domainterminal.Owner {
	return domainterminal.Owner{SpaceID: "sp"}
}

func (r *rig) spawnShell(
	t *testing.T,
	id string,
	owner domainterminal.Owner,
) (
	ent *entry.Entry,
) {
	t.Helper()
	require.NoError(t, r.reaps.Admit())
	s, err := session.New(renderer.New(), id, "/bin/sh", t.TempDir(), "", env.Pty(), 80, 24, 100)
	require.NoError(t, err)
	ent = &entry.Entry{ID: id, Owner: owner, State: entry.Live, Shell: s.Shell(), CWD: s.CWD()}
	r.enroll(t, ent, s)
	return ent
}

func (r *rig) spawnCommand(
	t *testing.T,
	id string,
	owner domainterminal.Owner,
) (
	ent *entry.Entry,
) {
	t.Helper()
	require.NoError(t, r.reaps.Admit())
	s, err := session.NewCommand(renderer.New(), id, []string{"/bin/cat"}, t.TempDir(), env.Pty(), 80, 24, 0)
	require.NoError(t, err)
	ent = &entry.Entry{ID: id, Owner: owner, Command: true, State: entry.Live, Shell: s.Shell(), CWD: s.CWD()}
	r.enroll(t, ent, s)
	return ent
}

func (r *rig) enroll(
	t *testing.T,
	ent *entry.Entry,
	s *session.Session,
) {
	t.Helper()
	t.Cleanup(s.Kill)
	ent.Sess.Store(s)
	r.reg.Register(ent)
	r.life.Watch(context.Background(), ent, s)
	r.reaps.Settle()
}

func (r *rig) suspended(
	id string,
	owner domainterminal.Owner,
) (
	ent *entry.Entry,
) {
	ent = &entry.Entry{ID: id, Owner: owner, State: entry.Suspended, Blob: []byte("blob")}
	r.reg.Register(ent)
	return ent
}

func (r *rig) suspendUntilParked(
	t *testing.T,
	ent *entry.Entry,
	suspend func(ctx context.Context),
) {
	t.Helper()
	require.Eventually(t, func() bool {
		suspend(context.Background())
		return stateOf(ent) == entry.Suspended
	}, awaitTimeout, pollInterval)
}

func (r *rig) suspendEntryWith(
	ent *entry.Entry,
	mode lifecycle.Mode,
) func(ctx context.Context) {
	return func(ctx context.Context) { r.life.SuspendEntry(ctx, ent, mode) }
}

func stateOf(
	ent *entry.Entry,
) entry.State {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	return ent.State
}

func awaitExited(
	t *testing.T,
	ent *entry.Entry,
) {
	t.Helper()
	require.Eventually(t, func() bool { return stateOf(ent) == entry.Exited }, awaitTimeout, pollInterval)
}

func liveShell(
	t *testing.T,
	r *rig,
) *entry.Entry {
	return r.spawnShell(t, "e", spaceOwner())
}

func liveCommand(
	t *testing.T,
	r *rig,
) *entry.Entry {
	return r.spawnCommand(t, "e", spaceOwner())
}

func parkedSession(
	_ *testing.T,
	r *rig,
) *entry.Entry {
	return r.suspended("e", spaceOwner())
}

func TestLifecycle_Kill(t *testing.T) {
	tests := []struct {
		name      string
		build     func(t *testing.T, r *rig) *entry.Entry
		wantState entry.State
	}{
		{name: "a live shell exits", build: liveShell, wantState: entry.Exited},
		{name: "a suspended session is removed", build: parkedSession, wantState: entry.Removed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			require.NoError(t, r.life.Kill(context.Background(), "e"))

			assert.Equal(t, tt.wantState, stateOf(ent))
			_, found := r.reg.Lookup("e")
			assert.False(t, found)
			require.ErrorIs(t, r.life.Kill(context.Background(), "e"), terminal.ErrSessionNotFound)
		})
	}
}

func TestLifecycle_KillReportsExitToTheOwner(t *testing.T) {
	r := newRig(t)
	ent := r.spawnCommand(t, "c", spaceOwner())
	exited := make(chan int, 1)
	ent.Mu.Lock()
	ent.OnExit = exitReporter(exited)
	ent.Mu.Unlock()

	require.NoError(t, r.life.Kill(context.Background(), "c"))

	select {
	case <-exited:
	case <-time.After(awaitTimeout):
		require.FailNow(t, "the exit callback never ran")
	}
}

func exitReporter(
	exited chan<- int,
) func(code int, screen string) {
	return func(
		code int,
		_ string,
	) {
		exited <- code
	}
}

func TestLifecycle_TerminateGraceful(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		wantErr   error
		wantState entry.State
	}{
		{name: "ends a live shell", id: "e", wantState: entry.Exited},
		{name: "reports an unknown session", id: "missing", wantErr: terminal.ErrSessionNotFound, wantState: entry.Live},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawnShell(t, "e", spaceOwner())

			err := r.life.TerminateGraceful(context.Background(), tt.id)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantState, stateOf(ent))
		})
	}
}

func TestLifecycle_KillThread(t *testing.T) {
	tests := []struct {
		name      string
		thread    string
		wantEnded []string
		wantKept  []string
	}{
		{name: "ends only that thread's sessions", thread: "t1", wantEnded: []string{"a", "b"}, wantKept: []string{"c"}},
		{name: "an unknown thread ends nothing", thread: "t9", wantKept: []string{"a", "b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ents := map[string]*entry.Entry{
				"a": r.suspended("a", domainterminal.Owner{SpaceID: "sp", ThreadID: "t1"}),
				"b": r.suspended("b", domainterminal.Owner{SpaceID: "sp", ThreadID: "t1"}),
				"c": r.suspended("c", domainterminal.Owner{SpaceID: "sp", ThreadID: "t2"}),
			}

			r.life.KillThread(context.Background(), tt.thread)

			assertAll(t, ents, tt.wantEnded, entry.Removed)
			assertAll(t, ents, tt.wantKept, entry.Suspended)
		})
	}
}

func assertAll(
	t *testing.T,
	ents map[string]*entry.Entry,
	ids []string,
	want entry.State,
) {
	for _, id := range ids {
		assert.Equal(t, want, stateOf(ents[id]), id)
	}
}

func TestLifecycle_Evict(t *testing.T) {
	tests := []struct {
		name      string
		build     func(t *testing.T, r *rig) *entry.Entry
		wantState entry.State
	}{
		{name: "a suspended session is removed", build: parkedSession, wantState: entry.Removed},
		{name: "a live session is left alone", build: liveShell, wantState: entry.Live},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			r.life.Evict(context.Background(), ent)

			assert.Equal(t, tt.wantState, stateOf(ent))
		})
	}
}

func TestLifecycle_SuspendParksAnIdleShell(t *testing.T) {
	r := newRig(t)
	ent := r.spawnShell(t, "e", spaceOwner())

	r.suspendUntilParked(t, ent, func(ctx context.Context) { r.life.Suspend(ctx, "e") })

	assert.Equal(t, "suspended", r.store.rows["e"].State)
}

func TestLifecycle_SuspendLeavesOthersAlone(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T, r *rig) *entry.Entry
		id    string
		want  entry.State
	}{
		{name: "a command session is never suspended", build: liveCommand, id: "e", want: entry.Live},
		{name: "an unknown session is a no-op", build: parkedSession, id: "missing", want: entry.Suspended},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			r.life.Suspend(context.Background(), tt.id)

			assert.Equal(t, tt.want, stateOf(ent))
		})
	}
}

func TestLifecycle_SuspendEntry(t *testing.T) {
	tests := []struct {
		name string
		mode lifecycle.Mode
	}{
		{name: "idle", mode: lifecycle.Idle},
		{name: "forced", mode: lifecycle.Forced},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawnShell(t, "e", spaceOwner())

			r.suspendUntilParked(t, ent, r.suspendEntryWith(ent, tt.mode))

			assert.Equal(t, "suspended", r.store.rows["e"].State)
		})
	}
}

func TestLifecycle_Shutdown(t *testing.T) {
	tests := []struct {
		name      string
		build     func(t *testing.T, r *rig) *entry.Entry
		wantState entry.State
		wantRows  int
	}{
		{name: "a shell is parked for the next start", build: liveShell, wantState: entry.Suspended, wantRows: 1},
		{name: "a command session is ended", build: liveCommand, wantState: entry.Exited},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			r.life.Shutdown(context.Background())

			assert.Equal(t, tt.wantState, stateOf(ent))
			assert.Empty(t, r.reg.IDs())
			assert.Len(t, r.store.rows, tt.wantRows)
		})
	}
}

func TestLifecycle_WatchEndsAnEntryWhenItsSessionExits(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "the shell exits by itself", input: "exit 3\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawnShell(t, "e", spaceOwner())

			require.NoError(t, ent.Live().Write([]byte(tt.input)))

			awaitExited(t, ent)
			_, found := r.reg.Lookup("e")
			assert.False(t, found)
		})
	}
}

func TestLifecycle_EndRunsTheExitCallbackWithTheScreen(t *testing.T) {
	tests := []struct {
		name     string
		to       entry.State
		exitCode int
	}{
		{name: "exited", to: entry.Exited, exitCode: 7},
		{name: "removed", to: entry.Removed, exitCode: lifecycle.NoExitCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.suspended("e", spaceOwner())
			var gotCode int
			ent.OnExit = codeRecorder(&gotCode)

			ent.Mu.Lock()
			effects := r.life.End(context.Background(), ent, tt.to, tt.exitCode)
			ent.Mu.Unlock()
			lifecycle.Run(effects)

			assert.Equal(t, tt.exitCode, gotCode)
			assert.Equal(t, tt.to, stateOf(ent))
			assert.Nil(t, ent.OnExit)
			assert.Nil(t, ent.Blob)
		})
	}
}

func codeRecorder(
	got *int,
) func(code int, screen string) {
	return func(
		code int,
		_ string,
	) {
		*got = code
	}
}
