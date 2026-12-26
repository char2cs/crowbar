package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestTxSave(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		fact      []byte
		wantSaved bool
		wantFacts int
	}{
		{name: "row and fact together", fact: []byte("fact"), wantSaved: true, wantFacts: 1},
		{name: "a refused fact leaves no row", fact: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ops, db := newOperations(t)

			_ = saveOperation(t, ops, tc.fact)

			got, err := ops.ByID(context.Background(), fullOperation(t).ID)
			require.NoError(t, err)
			assert.Equal(t, tc.wantSaved, got != nil)
			assert.Equal(t, tc.wantFacts, factCount(t, db))
		})
	}
}

func TestTxFindAndAll(t *testing.T) {
	t.Parallel()

	ops, _ := newOperations(t)
	saved := fullOperation(t)

	err := ops.Atomically(context.Background(), func(tx Tx) error {
		if err := tx.Save(context.Background(), saved, []byte("fact")); err != nil {
			return err
		}
		found, err := tx.Find(context.Background(), saved.ID)
		require.NoError(t, err)
		assert.Equal(t, &saved, found)
		missing, err := tx.Find(context.Background(), "missing")
		require.NoError(t, err)
		assert.Nil(t, missing)
		all, err := tx.All(context.Background())
		require.NoError(t, err)
		assert.Equal(t, []domainoperation.Operation{saved}, all)
		return nil
	})

	require.NoError(t, err)
}

func saveOperation(
	t *testing.T,
	ops Operations,
	fact []byte,
) error {
	t.Helper()
	return ops.Atomically(context.Background(), func(tx Tx) error {
		return tx.Save(context.Background(), fullOperation(t), fact)
	})
}
