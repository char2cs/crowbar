package persist

import (
	"context"
	"errors"
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

var errStoreDown = errors.New("store down")

type fakeStore struct {
	rows   map[string]sessionrow.Row
	failed error
}

func newFakeStore() *fakeStore {
	return &fakeStore{rows: map[string]sessionrow.Row{}}
}

func (s *fakeStore) Save(
	_ context.Context,
	row sessionrow.Row,
) error {
	if s.failed != nil {
		return s.failed
	}
	s.rows[row.ID] = row
	return nil
}

func (s *fakeStore) Delete(
	_ context.Context,
	id string,
) error {
	if s.failed != nil {
		return s.failed
	}
	delete(s.rows, id)
	return nil
}

func (s *fakeStore) List(
	_ context.Context,
) (
	rows []sessionrow.Row,
	err error,
) {
	if s.failed != nil {
		return nil, s.failed
	}
	for _, row := range s.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

func newArchive(
	t *testing.T,
) (
	*Archive,
	*fakeStore,
) {
	t.Helper()
	store := newFakeStore()
	now := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	return New(store, t.TempDir(), func() time.Time { return now }), store
}

func newLiveSession(
	t *testing.T,
) *session.Session {
	t.Helper()
	s, err := session.New(renderer.New(), "sess", "/bin/sh", t.TempDir(), "", spec.Pty(), 80, 24, 100)
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	return s
}

func TestArchive_SaveMeta(t *testing.T) {
	tests := []struct {
		name    string
		owner   domainterminal.Owner
		cwd     string
		state   string
		failed  error
		wantRow sessionrow.Row
		wantLen int
	}{
		{
			name:    "thread entry",
			owner:   domainterminal.Owner{ThreadID: "t", SpaceID: "sp", FolderID: "f"},
			cwd:     "/work",
			state:   RowDetached,
			wantRow: sessionrow.Row{ID: "e", ThreadID: "t", SpaceID: "sp", FolderID: "f", CWD: "/work", Shell: "sh", ProfileID: "p", State: RowDetached},
			wantLen: 1,
		},
		{
			name:    "store failure is logged not returned",
			owner:   domainterminal.Owner{SpaceID: "sp"},
			state:   RowSuspended,
			failed:  errStoreDown,
			wantLen: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			store.failed = tt.failed
			ent := &entry.Entry{ID: "e", Owner: tt.owner, CWD: tt.cwd, Shell: "sh", ProfileID: "p"}

			p.SaveMeta(context.Background(), ent, tt.state)

			assertSavedRow(t, store, tt.wantLen, tt.wantRow)
		})
	}
}

func TestArchive_SaveMetaPrefersTheLiveWorkingDirectory(t *testing.T) {
	p, store := newArchive(t)
	s := newLiveSession(t)
	ent := &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}, CWD: "/stale"}
	ent.Sess.Store(s)

	p.SaveMeta(context.Background(), ent, RowDetached)

	assert.Equal(t, s.CWD(), store.rows["e"].CWD)
}

func TestArchive_ScrollbackRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		owner domainterminal.Owner
	}{
		{name: "thread owner", owner: domainterminal.Owner{ThreadID: "t", SpaceID: "sp"}},
		{name: "space owner", owner: domainterminal.Owner{SpaceID: "sp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := newArchive(t)
			ent := &entry.Entry{ID: "e", Owner: tt.owner}

			require.NoError(t, p.WriteBuf(ent, []byte("scrollback")))

			assert.Equal(t, []byte("scrollback"), p.ReadScrollback(tt.owner, "e"))
			p.DeleteScrollback(tt.owner, "e")
			assert.Empty(t, p.ReadScrollback(tt.owner, "e"))
		})
	}
}

func TestArchive_Discard(t *testing.T) {
	tests := []struct {
		name     string
		failed   error
		wantRows int
	}{
		{name: "removes the row and the scrollback"},
		{name: "store failure still removes the scrollback", failed: errStoreDown, wantRows: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			ent := &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}}
			p.SaveMeta(context.Background(), ent, RowDetached)
			require.NoError(t, p.WriteBuf(ent, []byte("x")))
			store.failed = tt.failed

			p.Discard(context.Background(), ent)

			assert.Empty(t, p.ReadScrollback(ent.Owner, "e"))
			store.failed = nil
			rows, err := p.List(context.Background())
			require.NoError(t, err)
			assert.Len(t, rows, tt.wantRows)
		})
	}
}

func TestArchive_List(t *testing.T) {
	tests := []struct {
		name    string
		failed  error
		wantLen int
		wantErr error
	}{
		{name: "lists saved rows", wantLen: 1},
		{name: "returns the store failure", failed: errStoreDown, wantErr: errStoreDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			p.SaveMeta(context.Background(), &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}}, RowDetached)
			store.failed = tt.failed

			rows, err := p.List(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Len(t, rows, tt.wantLen)
		})
	}
}

func TestArchive_DeleteRow(t *testing.T) {
	tests := []struct {
		name     string
		failed   error
		wantRows int
	}{
		{name: "removes the row"},
		{name: "store failure is logged not returned", failed: errStoreDown, wantRows: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			p.SaveMeta(context.Background(), &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}}, RowDetached)
			store.failed = tt.failed

			p.DeleteRow(context.Background(), "e")

			store.failed = nil
			assert.Len(t, store.rows, tt.wantRows)
		})
	}
}

func TestArchive_Flush(t *testing.T) {
	tests := []struct {
		name     string
		state    entry.State
		command  bool
		wantRows int
	}{
		{name: "a live shell is flushed", state: entry.Live, wantRows: 1},
		{name: "a suspended entry is left alone", state: entry.Suspended},
		{name: "a command session is never persisted", state: entry.Live, command: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			ent := &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}, State: tt.state, Command: tt.command}
			ent.Sess.Store(newLiveSession(t))

			p.Flush(context.Background(), ent)

			assertDetachedRows(t, store, tt.wantRows)
			assertScrollbackKept(t, p, ent, tt.wantRows)
		})
	}
}

func TestArchive_OnDetach(t *testing.T) {
	tests := []struct {
		name     string
		state    entry.State
		command  bool
		wantRows int
	}{
		{name: "a detached live shell is persisted", state: entry.Live, wantRows: 1},
		{name: "a superseded entry is ignored", state: entry.Suspended},
		{name: "a command session is ignored", state: entry.Live, command: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newArchive(t)
			s := newLiveSession(t)
			ent := &entry.Entry{ID: "e", Owner: domainterminal.Owner{SpaceID: "sp"}, State: tt.state, Command: tt.command}
			ent.Sess.Store(s)

			p.OnDetach(context.Background(), ent, s)

			assertDetachedRows(t, store, tt.wantRows)
			assertLastActive(t, ent, tt.wantRows)
		})
	}
}

func assertSavedRow(
	t *testing.T,
	store *fakeStore,
	wantLen int,
	wantRow sessionrow.Row,
) {
	t.Helper()
	assert.Len(t, store.rows, wantLen)
	if wantLen > 0 {
		assert.Equal(t, wantRow, store.rows["e"])
	}
}

func assertDetachedRows(
	t *testing.T,
	store *fakeStore,
	wantRows int,
) {
	t.Helper()
	assert.Len(t, store.rows, wantRows)
	if wantRows > 0 {
		assert.Equal(t, RowDetached, store.rows["e"].State)
	}
}

func assertScrollbackKept(
	t *testing.T,
	a *Archive,
	ent *entry.Entry,
	wantRows int,
) {
	t.Helper()
	if wantRows > 0 {
		assert.NotEmpty(t, a.ReadScrollback(ent.Owner, "e"))
	}
}

func assertLastActive(
	t *testing.T,
	ent *entry.Entry,
	wantRows int,
) {
	t.Helper()
	if wantRows > 0 {
		assert.Equal(t, time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC), ent.LastActive)
	}
}
