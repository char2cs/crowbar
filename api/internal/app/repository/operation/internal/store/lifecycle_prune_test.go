package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestPrune(t *testing.T) {
	t.Parallel()

	tests := []pruneCase{
		{name: "keeps the newest settled", retained: 2, want: []string{"running", "done-2", "done-3"}},
		{name: "within the limit keeps all", retained: 10, want: []string{"running", "done-1", "done-2", "done-3"}},
		{name: "zero drops every settled", retained: 0, want: []string{"running"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type pruneCase struct {
	name     string
	retained int
	want     []string
}

func (c pruneCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := newOperations(t)
	require.NoError(t, ops.Atomically(context.Background(), func(tx Tx) error {
		if err := seed(context.Background(), tx); err != nil {
			return err
		}
		return tx.Prune(context.Background(), c.retained)
	}))

	all, err := ops.All(context.Background())

	require.NoError(t, err)
	assert.ElementsMatch(t, c.want, idsOf(all))
}

func seed(
	ctx context.Context,
	tx Tx,
) error {
	base := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	seeded := []domainoperation.Operation{operationAt("running", domainoperation.Running, base)}
	for i := 1; i <= 3; i++ {
		failed := operationAt(fmt.Sprintf("done-%d", i), domainoperation.Failed, base.Add(time.Duration(i)*time.Minute))
		seeded = append(seeded, failed)
	}
	for _, op := range seeded {
		if err := tx.Save(ctx, op, []byte("fact")); err != nil {
			return err
		}
	}
	return nil
}

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	return ids
}
