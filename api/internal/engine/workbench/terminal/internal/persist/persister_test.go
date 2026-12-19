package persist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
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

func newPersister(
	t *testing.T,
) (
	*Persister,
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
	s, err := session.New(renderer.New(), "sess", "/bin/sh", t.TempDir(), "", env.Pty(), 80, 24, 100)
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	return s
}

func TestPersister_SaveMeta(t *testing.T) {
	tests := []struct {
		name    string
		owner   entry.Owner
		cwd     string
		state   string
		failed  error
		wantRow sessionrow.Row
		wantLen int
	}{
		{
			name:    "thread entry",
			owner:   entry.Owner{ThreadID: "t", SpaceID: "sp", FolderID: "f"},
			cwd:     "/work",
			state:   RowDetached,
			wantRow: sessionrow.Row{ID: "e", ThreadID: "t", SpaceID: "sp", FolderID: "f", CWD: "/work", Shell: "sh", ProfileID: "p", State: RowDetached},
			wantLen: 1,
		},
		{
			name:    "store failure is logged not returned",
			owner:   entry.Owner{SpaceID: "sp"},
			state:   RowSuspended,
			failed:  errStoreDown,
			wantLen: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newPersister(t)
			store.failed = tt.failed
			ent := &entry.Entry{ID: "e", Owner: tt.owner, CWD: tt.cwd, Shell: "sh", ProfileID: "p"}

			p.SaveMeta(context.Background(), ent, tt.state)

			assert.Len(t, store.rows, tt.wantLen)
			if tt.wantLen > 0 {
				assert.Equal(t, tt.wantRow, store.rows["e"])
			}
		})
	}
}

func TestPersister_SaveMetaPrefersTheLiveWorkingDirectory(t *testing.T) {
	p, store := newPersister(t)
	s := newLiveSession(t)
	ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}, CWD: "/stale"}
	ent.Sess.Store(s)

	p.SaveMeta(context.Background(), ent, RowDetached)

	assert.Equal(t, s.CWD(), store.rows["e"].CWD)
}

func TestPersister_ScrollbackRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		owner entry.Owner
	}{
		{name: "thread owner", owner: entry.Owner{ThreadID: "t", SpaceID: "sp"}},
		{name: "space owner", owner: entry.Owner{SpaceID: "sp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := newPersister(t)
			ent := &entry.Entry{ID: "e", Owner: tt.owner}

			require.NoError(t, p.WriteBuf(ent, []byte("scrollback")))

			assert.Equal(t, []byte("scrollback"), p.ReadScrollback(tt.owner, "e"))
			p.DeleteScrollback(tt.owner, "e")
			assert.Empty(t, p.ReadScrollback(tt.owner, "e"))
		})
	}
}

func TestPersister_Discard(t *testing.T) {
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
			p, store := newPersister(t)
			ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}}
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

func TestPersister_List(t *testing.T) {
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
			p, store := newPersister(t)
			p.SaveMeta(context.Background(), &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}}, RowDetached)
			store.failed = tt.failed

			rows, err := p.List(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Len(t, rows, tt.wantLen)
		})
	}
}

func TestPersister_DeleteRow(t *testing.T) {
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
			p, store := newPersister(t)
			p.SaveMeta(context.Background(), &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}}, RowDetached)
			store.failed = tt.failed

			p.DeleteRow(context.Background(), "e")

			store.failed = nil
			assert.Len(t, store.rows, tt.wantRows)
		})
	}
}

func TestPersister_Flush(t *testing.T) {
	tests := []struct {
		name      string
		state     entry.State
		command   bool
		wantSaved bool
	}{
		{name: "a live shell is flushed", state: entry.Live, wantSaved: true},
		{name: "a suspended entry is left alone", state: entry.Suspended},
		{name: "a command session is never persisted", state: entry.Live, command: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newPersister(t)
			ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}, State: tt.state, Command: tt.command}
			ent.Sess.Store(newLiveSession(t))

			p.Flush(context.Background(), ent)

			assert.Equal(t, tt.wantSaved, len(store.rows) == 1)
			if tt.wantSaved {
				assert.Equal(t, RowDetached, store.rows["e"].State)
				assert.NotEmpty(t, p.ReadScrollback(ent.Owner, "e"))
			}
		})
	}
}

func TestPersister_OnDetach(t *testing.T) {
	tests := []struct {
		name      string
		state     entry.State
		command   bool
		wantSaved bool
	}{
		{name: "a detached live shell is persisted", state: entry.Live, wantSaved: true},
		{name: "a superseded entry is ignored", state: entry.Suspended},
		{name: "a command session is ignored", state: entry.Live, command: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, store := newPersister(t)
			s := newLiveSession(t)
			ent := &entry.Entry{ID: "e", Owner: entry.Owner{SpaceID: "sp"}, State: tt.state, Command: tt.command}
			ent.Sess.Store(s)

			p.OnDetach(context.Background(), ent, s)

			assert.Equal(t, tt.wantSaved, len(store.rows) == 1)
			if tt.wantSaved {
				assert.Equal(t, RowDetached, store.rows["e"].State)
				assert.Equal(t, time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC), ent.LastActive)
			}
		})
	}
}
