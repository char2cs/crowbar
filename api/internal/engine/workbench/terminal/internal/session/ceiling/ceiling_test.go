package ceiling

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

const (
	awaitTimeout = 20 * time.Second
	pollInterval = 10 * time.Millisecond
)

type memStore struct {
	mu   sync.Mutex
	rows map[string]sessionrow.Row
}

func (s *memStore) row(
	id string,
) (
	row sessionrow.Row,
	count int,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[id], len(s.rows)
}

func (s *memStore) Save(
	_ context.Context,
	row sessionrow.Row,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[row.ID] = row
	return nil
}

func (s *memStore) Delete(
	_ context.Context,
	id string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	reg     *lifecycle.Registry
	reaps   *lifecycle.Tracker
	store   *memStore
	life    *lifecycle.Lifecycle
	persist *persist.Archive
	home    string
}

func newRig(
	t *testing.T,
) *rig {
	t.Helper()
	store := &memStore{rows: map[string]sessionrow.Row{}}
	reaps := &lifecycle.Tracker{}
	reg := lifecycle.NewRegistry()
	home := t.TempDir()
	persister := persist.New(store, home, time.Now)
	return &rig{reg: reg, reaps: reaps, store: store, persist: persister, home: home, life: lifecycle.New(reg, persister, reaps)}
}

func (r *rig) ceiling(
	limits Limits,
) *Ceiling {
	return New(r.reg, r.life, r.persist, limits)
}

func (r *rig) spawnShell(
	t *testing.T,
	id string,
	owner domainterminal.Owner,
	lastActive time.Time,
) (
	ent *entry.Entry,
) {
	t.Helper()
	require.NoError(t, r.reaps.Admit())
	s, err := session.New(renderer.New(), id, "/bin/sh", t.TempDir(), "", spec.Pty(), 80, 24, 100)
	require.NoError(t, err)
	ent = &entry.Entry{ID: id, Owner: owner, State: entry.Live, Shell: s.Shell(), CWD: s.CWD(), LastActive: lastActive}
	r.enroll(t, ent, s)
	require.Eventually(t, s.IsIdle, awaitTimeout, pollInterval)
	return ent
}

func (r *rig) spawnCommand(
	t *testing.T,
	id string,
	owner domainterminal.Owner,
	lastActive time.Time,
) (
	ent *entry.Entry,
) {
	t.Helper()
	require.NoError(t, r.reaps.Admit())
	s, err := session.NewCommand(renderer.New(), id, []string{"/bin/cat"}, t.TempDir(), spec.Pty(), 80, 24, 0)
	require.NoError(t, err)
	ent = &entry.Entry{ID: id, Owner: owner, Command: true, State: entry.Live, Shell: s.Shell(), CWD: s.CWD(), LastActive: lastActive}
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

func (r *rig) spawnFleet(
	t *testing.T,
	owner domainterminal.Owner,
	base time.Time,
) (
	ents map[string]*entry.Entry,
) {
	t.Helper()
	ents = map[string]*entry.Entry{}
	for i, id := range []string{"a", "b", "c", "d"} {
		ents[id] = r.spawnShell(t, id, owner, base.Add(time.Duration(i)*time.Minute))
	}
	ents["other"] = r.spawnShell(t, "other", domainterminal.Owner{SpaceID: "sp", ThreadID: "t2"}, base)
	return ents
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
		spawn    func(r *rig, t *testing.T, id string, owner domainterminal.Owner, lastActive time.Time) *entry.Entry
		wantRows int
	}{
		{name: "a live shell is persisted as detached", spawn: (*rig).spawnShell, wantRows: 1},
		{name: "a command session is never persisted", spawn: (*rig).spawnCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.spawn(r, t, "e", domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}, time.Now())

			r.ceiling(DefaultLimits()).Sweep(context.Background())

			assertRows(t, r.store, tt.wantRows, persist.RowDetached)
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
			owner := domainterminal.Owner{SpaceID: "sp", ThreadID: "t1"}
			ents := r.spawnFleet(t, owner, base)
			limits := DefaultLimits()
			limits.SoftPerOwner = tt.soft

			r.ceiling(limits).Sweep(context.Background())

			assertStates(t, ents, tt.want)
		})
	}
}

func TestCeiling_SweepEnforcesTheSessionCeiling(t *testing.T) {
	tests := []struct {
		name       string
		spawn      func(r *rig, t *testing.T, id string, owner domainterminal.Owner, lastActive time.Time) *entry.Entry
		wantRemain int
		wantOldest entry.State
		wantNewest entry.State
	}{
		{name: "idle shells are parked then the oldest evicted", spawn: (*rig).spawnShell, wantRemain: 1, wantOldest: entry.Removed, wantNewest: entry.Suspended},
		{name: "command sessions are never touched", spawn: (*rig).spawnCommand, wantRemain: 2, wantOldest: entry.Live, wantNewest: entry.Live},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			base := time.Now()
			oldest := tt.spawn(r, t, "old", domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}, base)
			newest := tt.spawn(r, t, "new", domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}, base.Add(time.Minute))
			limits := DefaultLimits()
			limits.MaxSessions = 1
			limits.SoftPerOwner = 0

			r.ceiling(limits).Sweep(context.Background())

			assert.Len(t, r.reg.IDs(), tt.wantRemain)
			assert.Equal(t, tt.wantOldest, stateOf(oldest))
			assert.Equal(t, tt.wantNewest, stateOf(newest))
		})
	}
}

func TestRegression_Ceiling_ForgetsTheLongestUnusedNotTheFirstParked(t *testing.T) {
	r := newRig(t)
	base := time.Now().Add(-time.Hour)
	owner := domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}
	oldest := r.spawnShell(t, "old", owner, base)
	newest := r.spawnShell(t, "new", owner, base.Add(time.Minute))
	r.life.Suspend(context.Background(), "new")
	r.life.Suspend(context.Background(), "old")
	limits := DefaultLimits()
	limits.MaxSessions = 1

	r.ceiling(limits).Sweep(context.Background())

	assert.Equal(t, entry.Removed, stateOf(oldest))
	assert.Equal(t, entry.Suspended, stateOf(newest))
}

func TestSortOldestFirst_DecidesEqualTimesByID(t *testing.T) {
	at := time.Now()
	cs := []candidate{
		{ent: &entry.Entry{ID: "c"}, lastActive: at},
		{ent: &entry.Entry{ID: "a"}, lastActive: at},
		{ent: &entry.Entry{ID: "d"}, lastActive: at.Add(-time.Second)},
		{ent: &entry.Entry{ID: "b"}, lastActive: at},
	}

	sortOldestFirst(cs)

	ids := make([]string, 0, len(cs))
	for _, cand := range cs {
		ids = append(ids, cand.ent.ID)
	}
	assert.Equal(t, []string{"d", "a", "b", "c"}, ids)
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
			r.reg.Register(&entry.Entry{ID: "s", Owner: domainterminal.Owner{SpaceID: "sp"}, State: entry.Suspended, Blob: []byte("1234567890")})
			limits := DefaultLimits()
			limits.MaxModelBytes = tt.maxBytes

			r.ceiling(limits).Sweep(context.Background())

			assert.Len(t, r.reg.IDs(), tt.wantRemain)
		})
	}
}

func assertRows(
	t *testing.T,
	store *memStore,
	wantRows int,
	wantState string,
) {
	t.Helper()
	row, count := store.row("e")
	assert.Equal(t, wantRows, count)
	if wantRows > 0 {
		assert.Equal(t, wantState, row.State)
	}
}

func assertStates(
	t *testing.T,
	ents map[string]*entry.Entry,
	want map[string]entry.State,
) {
	t.Helper()
	for id, state := range want {
		assert.Equal(t, state, stateOf(ents[id]), id)
	}
}
