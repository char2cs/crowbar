package birth_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/theme"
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
	persister *persist.Persister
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
	t.Cleanup(func() { life.Shutdown(context.Background()) })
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

func defaultRig(
	t *testing.T,
) *rig {
	t.Helper()
	return newRig(t, fakeProfiles{}, fakeThemes{}, 100)
}

func TestBirth_Create(t *testing.T) {
	tests := []struct {
		name      string
		profiles  fakeProfiles
		profileID string
		drained   bool
		wantErr   error
	}{
		{name: "a default shell is born"},
		{
			name:      "a profile is honoured",
			profiles:  fakeProfiles{rows: map[string]profilerow.Row{"p": {ID: "p", Shell: "/bin/sh"}}},
			profileID: "p",
		},
		{name: "an unknown profile is refused", profileID: "missing", wantErr: catalog.ErrNotFound},
		{
			name:      "a profile lookup failure is reported",
			profiles:  fakeProfiles{err: errBackend},
			profileID: "p",
			wantErr:   errBackend,
		},
		{name: "births are refused once draining", drained: true, wantErr: reap.ErrShuttingDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.profiles, fakeThemes{}, 100)
			if tt.drained {
				<-r.reaps.Drain()
			}

			id, err := r.birth.Create(context.Background(), entry.Owner{SpaceID: "sp", ThreadID: "t"}, t.TempDir(), tt.profileID)

			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				assert.Empty(t, r.reg.IDs())
				return
			}
			ent, found := r.reg.Lookup(id)
			require.True(t, found)
			assert.Equal(t, entry.Live, ent.State)
			assert.Equal(t, "t", ent.Owner.ThreadID)
		})
	}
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

			id, err := r.birth.Create(context.Background(), entry.Owner{SpaceID: "sp"}, t.TempDir(), "p")

			require.NoError(t, err)
			s := r.reg.LiveSession(id)
			require.NotNil(t, s)
			require.Eventually(t, func() bool {
				text, _, _ := s.ScreenText(0)
				return strings.Contains(text, tt.want)
			}, awaitTimeout, 10*time.Millisecond)
		})
	}
}

func TestBirth_CreateCommand(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		drained bool
		wantErr error
	}{
		{name: "a command session is born", argv: []string{"/bin/cat"}},
		{name: "an empty argv is refused", argv: nil, wantErr: session.ErrEmptyCommand},
		{name: "a missing binary is reported", argv: []string{"crowbar-no-such-binary"}, wantErr: terminal.ErrCommandNotFound},
		{name: "births are refused once draining", argv: []string{"/bin/cat"}, drained: true, wantErr: reap.ErrShuttingDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := defaultRig(t)
			if tt.drained {
				<-r.reaps.Drain()
			}

			id, err := r.birth.CreateCommand(context.Background(), "sp", t.TempDir(), tt.argv, os.Environ(), nil)

			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				assert.Empty(t, r.reg.IDs())
				return
			}
			ent, found := r.reg.Lookup(id)
			require.True(t, found)
			assert.True(t, ent.Command)
			assert.Equal(t, "sp", ent.Owner.SpaceID)
		})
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
			select {
			case <-r.reaps.Drain():
			case <-time.After(awaitTimeout):
				require.FailNow(t, "the tracker was never released")
			}
		})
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
			for _, row := range tt.rows {
				r.store.rows[row.ID] = row
			}
			r.store.listErr = tt.listErr

			err := r.birth.RestorePersisted(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.ElementsMatch(t, tt.wantIDs, r.reg.IDs())
			for _, id := range tt.wantIDs {
				ent, _ := r.reg.Lookup(id)
				assert.Equal(t, entry.Suspended, ent.State)
			}
			if tt.wantErr == nil {
				var kept []string
				for id := range r.store.rows {
					kept = append(kept, id)
				}
				assert.ElementsMatch(t, tt.wantRows, kept)
			}
		})
	}
}

func TestBirth_Restore(t *testing.T) {
	tests := []struct {
		name    string
		cwd     func(t *testing.T) string
		drained bool
		wantCWD func(t *testing.T, cwd string) string
		wantErr error
	}{
		{
			name:    "a suspended shell respawns in its directory",
			cwd:     func(t *testing.T) string { return t.TempDir() },
			wantCWD: func(_ *testing.T, cwd string) string { return cwd },
		},
		{
			name: "a vanished directory falls back to home",
			cwd:  func(t *testing.T) string { return filepath.Join(t.TempDir(), "gone") },
			wantCWD: func(t *testing.T, _ string) string {
				home, err := os.UserHomeDir()
				require.NoError(t, err)
				return home
			},
		},
		{
			name:    "restores are refused once draining",
			cwd:     func(t *testing.T) string { return t.TempDir() },
			drained: true,
			wantErr: reap.ErrShuttingDown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := defaultRig(t)
			cwd := tt.cwd(t)
			ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}, State: entry.Suspended, Shell: "/bin/sh", CWD: cwd, Blob: []byte("old")}
			r.reg.Register(ent)
			if tt.drained {
				<-r.reaps.Drain()
			}

			ent.Mu.Lock()
			effects, err := r.birth.Restore(context.Background(), ent)
			ent.Mu.Unlock()
			lifecycle.Run(effects)

			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				assert.Equal(t, entry.Suspended, ent.State)
				return
			}
			assert.Equal(t, entry.Live, ent.State)
			assert.Equal(t, tt.wantCWD(t, cwd), ent.CWD)
			assert.Nil(t, ent.Blob)
			assert.Equal(t, persist.RowDetached, r.store.rows["e"].State)
		})
	}
}
