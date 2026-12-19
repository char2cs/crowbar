package ceiling

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	reg     *registry.Registry
	reaps   *reap.Tracker
	store   *memStore
	life    *lifecycle.Lifecycle
	persist *persist.Persister
	home    string
}

func newRig(
	t *testing.T,
) *rig {
	t.Helper()
	store := &memStore{rows: map[string]sessionrow.Row{}}
	reaps := &reap.Tracker{}
	reg := registry.New()
	home := t.TempDir()
	persister := persist.New(store, home, time.Now)
	return &rig{reg: reg, reaps: reaps, store: store, persist: persister, home: home, life: lifecycle.New(reg, persister, reaps, time.Now)}
}

func (r *rig) ceiling(
	limits Limits,
) *Ceiling {
	return New(r.reg, r.life, r.persist, limits)
}

func (r *rig) spawn(
	t *testing.T,
	id string,
	owner entry.Owner,
	command bool,
	lastActive time.Time,
) *entry.Entry {
	t.Helper()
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
	ent := &entry.Entry{ID: id, Owner: owner, Command: command, State: entry.Live, Shell: s.Shell(), CWD: s.CWD(), LastActive: lastActive}
	ent.Sess.Store(s)
	r.reg.Register(ent)
	r.life.Watch(context.Background(), ent, s)
	r.reaps.Settle()
	if !command {
		require.Eventually(t, s.IsIdle, awaitTimeout, pollInterval)
	}
	return ent
}

func stateOf(
	ent *entry.Entry,
) entry.State {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	return ent.State
}

func TestCeiling_SweepFlushesLiveScreens(t *testing.T) {
	tests := []struct {
		name     string
		command  bool
		wantRows int
	}{
		{name: "a live shell is persisted as detached", wantRows: 1},
		{name: "a command session is never persisted", command: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.spawn(t, "e", entry.Owner{SpaceID: "sp", ThreadID: "t"}, tt.command, time.Now())

			r.ceiling(DefaultLimits()).Sweep(context.Background())

			assert.Len(t, r.store.rows, tt.wantRows)
			if tt.wantRows > 0 {
				assert.Equal(t, persist.RowDetached, r.store.rows["e"].State)
			}
		})
	}
}

func TestCeiling_SweepSuspendsTheOldestIdleBeyondTheSoftLimit(t *testing.T) {
	tests := []struct {
		name string
		soft int
		want map[string]entry.State
	}{
		{
			name: "the two oldest of four are parked",
			soft: 2,
			want: map[string]entry.State{"a": entry.Suspended, "b": entry.Suspended, "c": entry.Live, "d": entry.Live, "other": entry.Live},
		},
		{
			name: "within the limit nothing is parked",
			soft: 10,
			want: map[string]entry.State{"a": entry.Live, "b": entry.Live, "c": entry.Live, "d": entry.Live, "other": entry.Live},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			base := time.Now()
			owner := entry.Owner{SpaceID: "sp", ThreadID: "t1"}
			ents := map[string]*entry.Entry{}
			for i, id := range []string{"a", "b", "c", "d"} {
				ents[id] = r.spawn(t, id, owner, false, base.Add(time.Duration(i)*time.Minute))
			}
			ents["other"] = r.spawn(t, "other", entry.Owner{SpaceID: "sp", ThreadID: "t2"}, false, base)
			limits := DefaultLimits()
			limits.SoftPerOwner = tt.soft

			r.ceiling(limits).Sweep(context.Background())

			for id, want := range tt.want {
				assert.Equal(t, want, stateOf(ents[id]), id)
			}
		})
	}
}

func TestCeiling_SweepEnforcesTheSessionCeiling(t *testing.T) {
	tests := []struct {
		name         string
		command      bool
		wantRemain   int
		wantSuspends bool
	}{
		{name: "idle shells are parked then the oldest evicted", wantRemain: 1, wantSuspends: true},
		{name: "command sessions are never touched", command: true, wantRemain: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			base := time.Now()
			oldest := r.spawn(t, "old", entry.Owner{SpaceID: "sp", ThreadID: "t"}, tt.command, base)
			newest := r.spawn(t, "new", entry.Owner{SpaceID: "sp", ThreadID: "t"}, tt.command, base.Add(time.Minute))
			limits := DefaultLimits()
			limits.MaxSessions = 1
			limits.SoftPerOwner = 0

			r.ceiling(limits).Sweep(context.Background())

			assert.Len(t, r.reg.IDs(), tt.wantRemain)
			if tt.wantSuspends {
				assert.Equal(t, entry.Removed, stateOf(oldest))
				assert.Equal(t, entry.Suspended, stateOf(newest))
				return
			}
			assert.Equal(t, entry.Live, stateOf(oldest))
			assert.Equal(t, entry.Live, stateOf(newest))
		})
	}
}

func TestCeiling_SweepEvictsSuspendedSessionsOverTheModelBudget(t *testing.T) {
	tests := []struct {
		name       string
		maxBytes   int64
		wantRemain int
	}{
		{name: "an over-budget suspended session is evicted", maxBytes: 1, wantRemain: 0},
		{name: "a session within budget stays", maxBytes: 1 << 20, wantRemain: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.reg.Register(&entry.Entry{ID: "s", Owner: entry.Owner{SpaceID: "sp"}, State: entry.Suspended, Blob: []byte("1234567890")})
			limits := DefaultLimits()
			limits.MaxModelBytes = tt.maxBytes

			r.ceiling(limits).Sweep(context.Background())

			assert.Len(t, r.reg.IDs(), tt.wantRemain)
		})
	}
}
