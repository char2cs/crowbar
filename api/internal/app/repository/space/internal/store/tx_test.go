package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestTx_AllSeesRowsSavedInTheSameTransaction(t *testing.T) {
	ctx := context.Background()
	s, _ := open(t)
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

func TestTx_AppendCommitsWithTheRow(t *testing.T) {
	ctx := context.Background()
	s, db := open(t)

	err := s.Atomically(ctx, func(tx store.Tx) error {
		return tx.Append(ctx, []byte("fact"))
	})

	require.NoError(t, err)
	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, []byte("fact"), entries[0].Fact)
}
