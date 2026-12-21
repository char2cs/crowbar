package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainorigin "github.com/char2cs/crowbar/api/internal/domain/origin"
)

func TestRowRoundTrip(t *testing.T) {
	t.Parallel()

	bare := operationAt("op-2", domainoperation.Running, fullOperation(t).CreatedAt)
	tests := []struct {
		name string
		op   domainoperation.Operation
	}{
		{name: "every field", op: fullOperation(t)},
		{name: "bare operation", op: bare},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mapped, err := fromOperation(tc.op)
			require.NoError(t, err)

			back, err := mapped.toOperation()

			require.NoError(t, err)
			assert.Equal(t, tc.op, back)
		})
	}
}

func TestRowDecodeRefusesCorruptColumns(t *testing.T) {
	t.Parallel()

	good, err := fromOperation(fullOperation(t))
	require.NoError(t, err)
	tests := []struct {
		name   string
		damage func(r row) row
	}{
		{name: "items", damage: func(r row) row { r.Items = "{"; return r }},
		{name: "error", damage: func(r row) row { r.Failure = "{"; return r }},
		{name: "action", damage: func(r row) row { r.Action = "{"; return r }},
		{name: "origin", damage: func(r row) row { r.OriginKind = "robot"; return r }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := tc.damage(good).toOperation()

			assert.Error(t, err)
		})
	}
}

func TestRowTableName(t *testing.T) {
	t.Parallel()

	assert.Equal(t, tableName, row{}.TableName())
	assert.Equal(t, domainorigin.Origin{}, mustOrigin(t, row{}))
}

func mustOrigin(
	t *testing.T,
	r row,
) domainorigin.Origin {
	t.Helper()
	origin, err := originOf(r)
	require.NoError(t, err)
	return origin
}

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
