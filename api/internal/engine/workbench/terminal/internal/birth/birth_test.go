package birth_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/birth"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/profile"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/theme"
)

const awaitTimeout = 20 * time.Second

var errBackend = errors.New("backend down")

type memStore struct {
	rows    map[string]sessionrow.Row
	listErr error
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
	rows []sessionrow.Row,
	err error,
) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	for _, row := range s.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

type fakeProfiles struct {
	rows map[string]profilerow.Row
	err  error
}

func (f fakeProfiles) Get(
	_ context.Context,
	id string,
) (
	profilerow.Row,
	bool,
	error,
) {
	row, ok := f.rows[id]
	return row, ok, f.err
}

type fakeThemes struct {
	row themerow.Row
	ok  bool
	err error
}

func (f fakeThemes) Get(
	_ context.Context,
) (
	themerow.Row,
	bool,
	error,
) {
	return f.row, f.ok, f.err
}

type rig struct {
	birth     *birth.Birth
	reg       *registry.Registry
	reaps     *reap.Tracker
	life      *lifecycle.Lifecycle
	persister *persist.Archive
	store     *memStore
	home      string
}

func newRig(
	t *testing.T,
	profiles fakeProfiles,
	themes fakeThemes,
	maxSessions int,
) *rig {
	t.Helper()
	store := &memStore{rows: map[string]sessionrow.Row{}}
	reaps := &reap.Tracker{}
	reg := registry.New()
	home := t.TempDir()
	persister := persist.New(store, home, time.Now)
	life := lifecycle.New(reg, persister, reaps, time.Now)
	t.Cleanup(shutdownOf(life))
	return &rig{
		birth:     birth.New(reg, life, persister, reaps, renderer.New(), themes, profiles, maxSessions),
		reg:       reg,
		reaps:     reaps,
		life:      life,
		persister: persister,
		store:     store,
		home:      home,
	}
}

func shutdownOf(
	life *lifecycle.Lifecycle,
) func() {
	return func() { life.Shutdown(context.Background()) }
}

func defaultRig(
	t *testing.T,
) *rig {
	t.Helper()
	return newRig(t, fakeProfiles{}, fakeThemes{}, 100)
}

func drain(
	r *rig,
) {
	<-r.reaps.Drain()
}

func untouched(
	_ *rig,
) {
}

func assertBirth(
	t *testing.T,
	r *rig,
	id string,
	err error,
	wantErr error,
	verify func(t *testing.T, ent *entry.Entry),
) {
	t.Helper()
	require.ErrorIs(t, err, wantErr)
	if wantErr != nil {
		assert.Empty(t, r.reg.IDs())
		return
	}
	ent, found := r.reg.Lookup(id)
	require.True(t, found)
	verify(t, ent)
}

func verifyShell(
	t *testing.T,
	ent *entry.Entry,
) {
	assert.Equal(t, entry.Live, ent.State)
	assert.Equal(t, "t", ent.Owner.ThreadID)
}

func verifyCommand(
	t *testing.T,
	ent *entry.Entry,
) {
	assert.True(t, ent.Command)
	assert.Equal(t, "sp", ent.Owner.SpaceID)
}

func TestBirth_Create(t *testing.T) {
	tests := []struct {
		name      string
		profiles  fakeProfiles
		profileID string
		prepare   func(r *rig)
		wantErr   error
	}{
		{name: "a default shell is born", prepare: untouched},
		{
			name:      "a profile is honoured",
			profiles:  fakeProfiles{rows: map[string]profilerow.Row{"p": {ID: "p", Shell: "/bin/sh"}}},
			profileID: "p",
			prepare:   untouched,
		},
		{name: "an unknown profile is refused", profileID: "missing", prepare: untouched, wantErr: catalog.ErrNotFound},
		{
			name:      "a profile lookup failure is reported",
			profiles:  fakeProfiles{err: errBackend},
			profileID: "p",
			prepare:   untouched,
			wantErr:   errBackend,
		},
		{name: "births are refused once draining", prepare: drain, wantErr: reap.ErrShuttingDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.profiles, fakeThemes{}, 100)
			tt.prepare(r)

			id, err := r.birth.Create(context.Background(), domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}, t.TempDir(), tt.profileID)

			assertBirth(t, r, id, err, tt.wantErr, verifyShell)
		})
	}
}

func awaitScreenContains(
	t *testing.T,
	s *session.Session,
	want string,
) {
	t.Helper()
	require.Eventually(t, func() bool {
		text, _, _ := s.ScreenText(0)
		return strings.Contains(text, want)
	}, awaitTimeout, 10*time.Millisecond)
}

func TestBirth_CreateRunsProfileStartupCommands(t *testing.T) {
	tests := []struct {
		name     string
		commands profilerow.Commands
		want     string
	}{
		{name: "a startup command runs in the new shell", commands: profilerow.Commands{"echo startup-42"}, want: "startup-42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profiles := fakeProfiles{rows: map[string]profilerow.Row{"p": {ID: "p", Shell: "/bin/sh", StartupCommands: tt.commands}}}
			r := newRig(t, profiles, fakeThemes{}, 100)

			id, err := r.birth.Create(context.Background(), domainterminal.Owner{SpaceID: "sp"}, t.TempDir(), "p")

			require.NoError(t, err)
			s := r.reg.LiveSession(id)
			require.NotNil(t, s)
			awaitScreenContains(t, s, tt.want)
		})
	}
}

func TestBirth_CreateCommand(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		prepare func(r *rig)
		wantErr error
	}{
		{name: "a command session is born", argv: []string{"/bin/cat"}, prepare: untouched},
		{name: "an empty argv is refused", argv: nil, prepare: untouched, wantErr: session.ErrEmptyCommand},
		{name: "a missing binary is reported", argv: []string{"crowbar-no-such-binary"}, prepare: untouched, wantErr: terminal.ErrCommandNotFound},
		{name: "births are refused once draining", argv: []string{"/bin/cat"}, prepare: drain, wantErr: reap.ErrShuttingDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := defaultRig(t)
			tt.prepare(r)

			id, err := r.birth.CreateCommand(context.Background(), "sp", t.TempDir(), tt.argv, os.Environ(), nil)

			assertBirth(t, r, id, err, tt.wantErr, verifyCommand)
		})
	}
}

func awaitReleased(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	select {
	case <-r.reaps.Drain():
	case <-time.After(awaitTimeout):
		require.FailNow(t, "the tracker was never released")
	}
}

func TestBirth_AFailedBirthReleasesTheReapTracker(t *testing.T) {
	tests := []struct {
		name string
		argv []string
	}{
		{name: "a missing binary", argv: []string{"crowbar-no-such-binary"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := defaultRig(t)

			_, err := r.birth.CreateCommand(context.Background(), "sp", t.TempDir(), tt.argv, os.Environ(), nil)

			require.Error(t, err)
			awaitReleased(t, r)
		})
	}
}

func (r *rig) seed(
	rows []sessionrow.Row,
) {
	for _, row := range rows {
		r.store.rows[row.ID] = row
	}
}

func (r *rig) storedIDs() (
	ids []string,
) {
	for id := range r.store.rows {
		ids = append(ids, id)
	}
	return ids
}

func (r *rig) assertSuspended(
	t *testing.T,
	ids []string,
) {
	for _, id := range ids {
		ent, _ := r.reg.Lookup(id)
		assert.Equal(t, entry.Suspended, ent.State)
	}
}

func TestBirth_RestorePersisted(t *testing.T) {
	base := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		rows        []sessionrow.Row
		maxSessions int
		listErr     error
		wantIDs     []string
		wantRows    []string
		wantErr     error
	}{
		{
			name:        "a thread row comes back suspended",
			rows:        []sessionrow.Row{{ID: "a", ThreadID: "t", SpaceID: "sp", LastActiveAt: base}},
			maxSessions: 10,
			wantIDs:     []string{"a"},
			wantRows:    []string{"a"},
		},
		{
			name:        "an ownerless row is dropped",
			rows:        []sessionrow.Row{{ID: "orphan"}},
			maxSessions: 10,
		},
		{
			name: "the oldest rows are evicted over the cap",
			rows: []sessionrow.Row{
				{ID: "old", ThreadID: "t", SpaceID: "sp", LastActiveAt: base},
				{ID: "new", ThreadID: "t", SpaceID: "sp", LastActiveAt: base.Add(time.Hour)},
			},
			maxSessions: 1,
			wantIDs:     []string{"new"},
			wantRows:    []string{"new"},
		},
		{name: "a list failure is reported", listErr: errBackend, maxSessions: 10, wantErr: errBackend},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, fakeProfiles{}, fakeThemes{}, tt.maxSessions)
			r.seed(tt.rows)
			r.store.listErr = tt.listErr

			err := r.birth.RestorePersisted(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.ElementsMatch(t, tt.wantIDs, r.reg.IDs())
			r.assertSuspended(t, tt.wantIDs)
			assert.ElementsMatch(t, tt.wantRows, r.storedIDs())
		})
	}
}

func TestBirth_Restore(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	tests := []struct {
		name         string
		cwd          func(t *testing.T) string
		prepare      func(r *rig)
		wantCWD      func(cwd string) string
		wantState    entry.State
		wantBlob     []byte
		wantRowState string
		wantErr      error
	}{
		{
			name:         "a suspended shell respawns in its directory",
			cwd:          func(t *testing.T) string { return t.TempDir() },
			prepare:      untouched,
			wantCWD:      func(cwd string) string { return cwd },
			wantState:    entry.Live,
			wantRowState: persist.RowDetached,
		},
		{
			name:         "a vanished directory falls back to home",
			cwd:          func(t *testing.T) string { return filepath.Join(t.TempDir(), "gone") },
			prepare:      untouched,
			wantCWD:      func(string) string { return home },
			wantState:    entry.Live,
			wantRowState: persist.RowDetached,
		},
		{
			name:      "restores are refused once draining",
			cwd:       func(t *testing.T) string { return t.TempDir() },
			prepare:   drain,
			wantCWD:   func(cwd string) string { return cwd },
			wantState: entry.Suspended,
			wantBlob:  []byte("old"),
			wantErr:   reap.ErrShuttingDown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := defaultRig(t)
			cwd := tt.cwd(t)
			ent := &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}, State: entry.Suspended, Shell: "/bin/sh", CWD: cwd, Blob: []byte("old")}
			r.reg.Register(ent)
			tt.prepare(r)

			ent.Mu.Lock()
			effects, err := r.birth.Restore(context.Background(), ent)
			ent.Mu.Unlock()
			lifecycle.Run(effects)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantState, ent.State)
			assert.Equal(t, tt.wantCWD(cwd), ent.CWD)
			assert.Equal(t, tt.wantBlob, ent.Blob)
			assert.Equal(t, tt.wantRowState, r.store.rows["e"].State)
		})
	}
}
