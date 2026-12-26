package store_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestTx_AllSeesRowsSavedInTheSameTransaction(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	saveAll(t, s, space.Space{ID: "a"})

	err := s.Atomically(ctx, func(tx store.Tx) error {
		if err := tx.Save(ctx, space.Space{ID: "b"}); err != nil {
			return err
		}
		all, err := tx.All(ctx)
		require.NoError(t, err)
		assert.Len(t, all, 2)
		return nil
	})

	require.NoError(t, err)
}

type announceCase struct {
	name string
	fail error
	want int
}

func TestAnnounce_CommitsAndRollsBackWithTheRow(t *testing.T) {
	tests := []announceCase{
		{name: "committed", want: 1},
		{name: "rolled back", fail: assert.AnError},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c announceCase) check(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	rows, err := store.New(db)
	require.NoError(t, err)

	err = rows.Atomically(ctx, func(tx store.Tx) error {
		require.NoError(t, tx.Announce(ctx, event.SpaceChanged, space.Space{ID: "s1", Name: "Work"}))
		return c.fail
	})

	require.ErrorIs(t, err, c.fail)
	assertAnnounced(t, db, c.want)
}

func assertAnnounced(
	t *testing.T,
	db *gorm.DB,
	want int,
) {
	t.Helper()
	ctx := context.Background()
	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	require.Len(t, entries, want)
	for _, entry := range entries {
		assertSpaceChanged(t, entry.Fact)
	}
}

func assertSpaceChanged(
	t *testing.T,
	raw []byte,
) {
	t.Helper()
	var fact struct {
		Name    string `json:"name"`
		Space   string `json:"space"`
		Payload struct {
			Name string `json:"name"`
		} `json:"payload"`
	}
	require.NoError(t, json.Unmarshal(raw, &fact))
	assert.Equal(t, "space.changed", fact.Name)
	assert.Equal(t, "s1", fact.Space)
	assert.Equal(t, "Work", fact.Payload.Name)
}
