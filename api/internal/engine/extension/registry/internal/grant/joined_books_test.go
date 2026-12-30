package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

type joinable struct {
	*memory
	joined []any
}

func (j *joinable) AtomicallyWithin(
	ctx context.Context,
	native any,
	fn func(tx store.Tx[grant.Book, extension.ID]) error,
) error {
	j.joined = append(j.joined, native)
	return j.Atomically(ctx, fn)
}

type joinCase struct {
	name  string
	joins bool
}

func TestTurnOnJoinsTheTransactionOfAStoreThatCan(t *testing.T) {
	tests := []joinCase{
		{name: "a store that can join writes in the given transaction", joins: true},
		{name: "one that cannot writes by itself"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt joinCase) run(
	t *testing.T,
) {
	ctx := t.Context()
	stored := &joinable{memory: newMemory()}
	grants := grant.New(stored.memory, stored.memory, stored.memory)
	if tt.joins {
		grants = grant.New(stored, stored, stored)
	}
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))

	_, err := grants.TurnOn(ctx, "outer", grant.Turn{Extension: gitID})

	require.NoError(t, err)
	assert.Equal(t, grant.Approved, states(t, grants)[grant.MCP])
	assert.Equal(t, tt.joins, len(stored.joined) == 1 && stored.joined[0] == "outer")
}
