package store

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestByID(t *testing.T) {
	t.Parallel()

	ops, _ := newOperations(t)
	saved := fullOperation(t)
	require.NoError(t, ops.Atomically(context.Background(), func(tx Tx) error {
		return tx.Save(context.Background(), saved, []byte("fact"))
	}))
	tests := []struct {
		name string
		id   string
		want *domainoperation.Operation
	}{
		{name: "known", id: saved.ID, want: &saved},
		{name: "unknown", id: "missing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := ops.ByID(context.Background(), tc.id)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAll(t *testing.T) {
	t.Parallel()

	ops, _ := newOperations(t)
	first, second := fullOperation(t), fullOperation(t)
	second.ID = "op-2"
	second.UpdatedAt = first.UpdatedAt.Add(-1)
	require.NoError(t, ops.Atomically(context.Background(), func(tx Tx) error {
		if err := tx.Save(context.Background(), first, []byte("fact")); err != nil {
			return err
		}
		return tx.Save(context.Background(), second, []byte("fact"))
	}))

	all, err := ops.All(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []domainoperation.Operation{second, first}, all)
}

func TestAtomicallyRollsBackOnError(t *testing.T) {
	t.Parallel()

	ops, db := newOperations(t)
	refusal := errors.New("refused")

	err := ops.Atomically(context.Background(), func(tx Tx) error {
		if err := tx.Save(context.Background(), fullOperation(t), []byte("fact")); err != nil {
			return err
		}
		return refusal
	})

	require.ErrorIs(t, err, refusal)
	got, err := ops.ByID(context.Background(), fullOperation(t).ID)
	require.NoError(t, err)
	assert.Nil(t, got)
	assert.Zero(t, factCount(t, db))
}
