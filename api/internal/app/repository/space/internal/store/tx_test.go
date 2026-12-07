package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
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
