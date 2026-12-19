package lifecycle_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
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

func (r *rig) spawn(
	t *testing.T,
	id string,
	owner entry.Owner,
	command bool,
) *entry.Entry {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, r.reaps.Admit())
	var (
		s   *session.Session
		err error
	)
	if command {
		s, err = session.NewCommand(renderer.New(), id, []string{"/bin/cat"}, t.TempDir(), env.Pty(), 80, 24, 0)
	} else {
		s, err = session.New(renderer.New(), id, "/bin/sh", t.TempDir(), "", env.Pty(), 80, 24, 100)
	}
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	ent := &entry.Entry{ID: id, Owner: owner, Command: command, State: entry.Live, Shell: s.Shell(), CWD: s.CWD()}
	ent.Sess.Store(s)
	r.reg.Register(ent)
	r.life.Watch(ctx, ent, s)
	r.reaps.Settle()
	return ent
}

func (r *rig) suspended(
	id string,
	owner entry.Owner,
) *entry.Entry {
	ent := &entry.Entry{ID: id, Owner: owner, State: entry.Suspended, Blob: []byte("blob")}
	r.reg.Register(ent)
	return ent
}

func stateOf(
	ent *entry.Entry,
) entry.State {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	return ent.State
}

func TestLifecycle_Kill(t *testing.T) {
	tests := []struct {
		name      string
		build     func(t *testing.T, r *rig) *entry.Entry
		wantState entry.State
	}{
		{
			name:      "a live shell exits",
			build:     func(t *testing.T, r *rig) *entry.Entry { return r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false) },
			wantState: entry.Exited,
		},
		{
			name:      "a suspended session is removed",
			build:     func(_ *testing.T, r *rig) *entry.Entry { return r.suspended("e", entry.Owner{SpaceID: "sp"}) },
			wantState: entry.Removed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			require.NoError(t, r.life.Kill(context.Background(), "e"))

			assert.Equal(t, tt.wantState, stateOf(ent))
			_, found := r.reg.Lookup("e")
			assert.False(t, found)
			require.ErrorIs(t, r.life.Kill(context.Background(), "e"), domain.ErrTerminalSessionNotFound)
		})
	}
}

func TestLifecycle_KillReportsExitToTheOwner(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "a command session reports its exit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawn(t, "c", entry.Owner{SpaceID: "sp"}, true)
			exited := make(chan int, 1)
			ent.Mu.Lock()
			ent.OnExit = func(code int, _ string) { exited <- code }
			ent.Mu.Unlock()

			require.NoError(t, r.life.Kill(context.Background(), "c"))

			select {
			case <-exited:
			case <-time.After(awaitTimeout):
				require.FailNow(t, "the exit callback never ran")
			}
		})
	}
}

func TestLifecycle_TerminateGraceful(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "ends a live shell", id: "e"},
		{name: "reports an unknown session", id: "missing", wantErr: domain.ErrTerminalSessionNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false)

			err := r.life.TerminateGraceful(context.Background(), tt.id)

			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil {
				assert.Equal(t, entry.Exited, stateOf(ent))
			}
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
				"a": r.suspended("a", entry.Owner{SpaceID: "sp", ThreadID: "t1"}),
				"b": r.suspended("b", entry.Owner{SpaceID: "sp", ThreadID: "t1"}),
				"c": r.suspended("c", entry.Owner{SpaceID: "sp", ThreadID: "t2"}),
			}

			r.life.KillThread(context.Background(), tt.thread)

			for _, id := range tt.wantEnded {
				assert.Equal(t, entry.Removed, stateOf(ents[id]), id)
			}
			for _, id := range tt.wantKept {
				assert.Equal(t, entry.Suspended, stateOf(ents[id]), id)
			}
		})
	}
}

func TestLifecycle_Evict(t *testing.T) {
	tests := []struct {
		name      string
		build     func(t *testing.T, r *rig) *entry.Entry
		wantState entry.State
	}{
		{
			name:      "a suspended session is removed",
			build:     func(_ *testing.T, r *rig) *entry.Entry { return r.suspended("e", entry.Owner{SpaceID: "sp"}) },
			wantState: entry.Removed,
		},
		{
			name:      "a live session is left alone",
			build:     func(t *testing.T, r *rig) *entry.Entry { return r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false) },
			wantState: entry.Live,
		},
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

func TestLifecycle_Suspend(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T, r *rig) *entry.Entry
		id    string
		want  entry.State
	}{
		{
			name:  "an idle shell is parked",
			build: func(t *testing.T, r *rig) *entry.Entry { return r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false) },
			id:    "e",
			want:  entry.Suspended,
		},
		{
			name:  "a command session is never suspended",
			build: func(t *testing.T, r *rig) *entry.Entry { return r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, true) },
			id:    "e",
			want:  entry.Live,
		},
		{
			name:  "an unknown session is a no-op",
			build: func(_ *testing.T, r *rig) *entry.Entry { return r.suspended("other", entry.Owner{SpaceID: "sp"}) },
			id:    "missing",
			want:  entry.Suspended,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := tt.build(t, r)

			if tt.want == entry.Suspended && tt.id == "e" {
				require.Eventually(t, func() bool {
					r.life.Suspend(context.Background(), tt.id)
					return stateOf(ent) == entry.Suspended
				}, awaitTimeout, pollInterval)
				assert.Equal(t, "suspended", r.store.rows["e"].State)
				return
			}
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
		{name: "idle"},
		{name: "forced", mode: lifecycle.Forced},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false)
			mode := tt.mode
			if mode == 0 {
				mode = lifecycle.Idle
			}

			require.Eventually(t, func() bool {
				r.life.SuspendEntry(context.Background(), ent, mode)
				return stateOf(ent) == entry.Suspended
			}, awaitTimeout, pollInterval)

			assert.Equal(t, "suspended", r.store.rows["e"].State)
		})
	}
}

func TestLifecycle_Shutdown(t *testing.T) {
	tests := []struct {
		name      string
		command   bool
		wantState entry.State
		wantRows  int
	}{
		{name: "a shell is parked for the next start", wantState: entry.Suspended, wantRows: 1},
		{name: "a command session is ended", command: true, wantState: entry.Exited},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			ent := r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, tt.command)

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
			ent := r.spawn(t, "e", entry.Owner{SpaceID: "sp"}, false)

			require.NoError(t, ent.Live().Write([]byte(tt.input)))

			require.Eventually(t, func() bool { return stateOf(ent) == entry.Exited }, awaitTimeout, pollInterval)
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
			ent := r.suspended("e", entry.Owner{SpaceID: "sp"})
			var gotCode int
			ent.OnExit = func(code int, _ string) { gotCode = code }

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
