package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestServeContext(t *testing.T) {
	root := mustOrigin(t, origin.OriginKindAgent, "claude")
	tests := []struct {
		name     string
		consumer extension.ID
		ordinal  int
		key      idempotency.Key
	}{
		{name: "callee inherits the callers scope", consumer: "deploy", ordinal: 2, key: "key-1/interop-2"},
		{name: "first interop call", consumer: "deploy", key: "key-1/interop-0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newContract()
			caller := c.Action(sampleCall(), root)

			built, next, err := c.Serve(caller, tt.consumer, tt.ordinal, contract.ContextChain{})

			require.NoError(t, err)
			require.Equal(t, 1, next.Depth())
			require.Equal(t, root, built.Origin)
			require.Equal(t, tt.consumer, built.Caller)
			require.Equal(t, caller.Deadline, built.Deadline)
			require.Equal(t, caller.TraceID, built.TraceID)
			require.Equal(t, caller.HostID, built.HostID)
			require.Equal(t, caller.SpaceID, built.SpaceID)
			require.Equal(t, caller.SpaceRoot, built.SpaceRoot)
			require.Equal(t, tt.key, built.IdempotencyKey)
			require.Empty(t, built.Params)
			require.Empty(t, built.FolderID)
			require.Empty(t, built.FolderKey)
			require.Empty(t, built.ThreadID)
			require.Empty(t, built.Cwd)
		})
	}
}

func TestServeContextRefusesLoops(t *testing.T) {
	tests := []struct {
		name     string
		path     []extension.ID
		consumer extension.ID
	}{
		{name: "consumer already in the chain", path: []extension.ID{"deploy"}, consumer: "deploy"},
		{name: "chain at the depth cap", path: []extension.ID{"a", "b", "c", "d"}, consumer: "e"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newContract()
			caller := c.Action(sampleCall(), origin.UserOrigin())
			chain, err := descend(tt.path)
			require.NoError(t, err)

			_, next, err := c.Serve(caller, tt.consumer, 0, chain)

			require.ErrorIs(t, err, model.ErrDenied)
			require.Equal(t, chain.Depth(), next.Depth())
		})
	}
}
