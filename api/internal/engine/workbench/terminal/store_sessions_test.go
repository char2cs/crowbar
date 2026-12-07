package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type steppingClock struct {
	now time.Time
}

func (c *steppingClock) tick() time.Time {
	c.now = c.now.Add(time.Hour)
	return c.now
}

func sessionKey(
	s terminal.StoreSession,
) string {
	return s.ID
}

func newSessions() (
	sessions *terminal.StoreSessions,
	rows *memRows[terminal.StoreSession],
	clock *steppingClock,
) {
	clock = &steppingClock{now: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)}
	rows = newMemRows(sessionKey)
	return terminal.NewStoreSessions(rows, clock.tick), rows, clock
}

func TestStoreSessions_SaveKeepsCreatedAt(t *testing.T) {
	ctx := context.Background()
	s, _, clock := newSessions()
	first := terminal.StoreSession{ID: "s1", ThreadID: "t1", State: "running", LastActiveAt: clock.now}
	require.NoError(t, s.Save(ctx, first))

	second := first
	second.State = "idle"
	second.LastActiveAt = clock.now.Add(5 * time.Hour)
	require.NoError(t, s.Save(ctx, second))

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "idle", list[0].State)
	assert.Equal(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), list[0].CreatedAt)
	assert.Equal(t, second.LastActiveAt, list[0].LastActiveAt)
}

func TestStoreSessions_SaveRoundTripsFields(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		session terminal.StoreSession
	}{
		{
			name: "thread session",
			session: terminal.StoreSession{
				ID: "a", ThreadID: "t", SpaceID: "sp", CWD: "/x", Shell: "sh", ProfileID: "p", State: "running",
			},
		},
		{
			name:    "space session",
			session: terminal.StoreSession{ID: "b", SpaceID: "sp", CWD: "/", State: "exited"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newSessions()
			require.NoError(t, s.Save(ctx, tt.session))

			list, err := s.List(ctx)
			require.NoError(t, err)
			require.Len(t, list, 1)
			want := tt.session
			want.CreatedAt = list[0].CreatedAt
			assert.Equal(t, want, list[0])
			assert.False(t, list[0].CreatedAt.IsZero())
		})
	}
}

func TestStoreSessions_Delete(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newSessions()
	require.NoError(t, s.Save(ctx, terminal.StoreSession{ID: "keep"}))
	require.NoError(t, s.Save(ctx, terminal.StoreSession{ID: "drop"}))

	require.NoError(t, s.Delete(ctx, "drop"))

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "keep", list[0].ID)
}

func TestStoreSessions_DeleteUnknownIsNoOp(t *testing.T) {
	s, _, _ := newSessions()

	assert.NoError(t, s.Delete(context.Background(), "missing"))
}

func TestStoreSessions_ListEmpty(t *testing.T) {
	s, _, _ := newSessions()

	list, err := s.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestStoreSessions_WrapsStoreFailures(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(s *terminal.StoreSessions) error
	}{
		{name: "save", call: func(s *terminal.StoreSessions) error {
			return s.Save(ctx, terminal.StoreSession{ID: "x"})
		}},
		{name: "delete", call: func(s *terminal.StoreSessions) error {
			return s.Delete(ctx, "x")
		}},
		{name: "list", call: func(s *terminal.StoreSessions) error {
			_, err := s.List(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, rows, _ := newSessions()
			rows.fail()

			assert.ErrorIs(t, tt.call(s), errStoreDown)
		})
	}
}
