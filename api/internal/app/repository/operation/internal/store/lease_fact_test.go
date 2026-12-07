package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTxAppendFact(t *testing.T) {
	t.Parallel()

	tests := []factCase{
		{name: "writes the fact", fact: []byte("fact"), wantFacts: 1},
		{name: "refuses an empty fact", fact: nil, wantFacts: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type factCase struct {
	name      string
	fact      []byte
	wantFacts int
}

func (c factCase) check(t *testing.T) {
	t.Parallel()

	ops, db := newOperations(t)

	_ = ops.Atomically(context.Background(), func(tx Tx) error {
		return tx.AppendFact(context.Background(), c.fact)
	})

	require.Equal(t, c.wantFacts, factCount(t, db))
}
