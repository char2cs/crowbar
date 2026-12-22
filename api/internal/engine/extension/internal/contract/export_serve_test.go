package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestServeCarriesTheCallerAndItsKey(t *testing.T) {
	tests := []struct {
		name    string
		ordinal int
		key     string
	}{
		{name: "first interop call", ordinal: 0, key: "key-1/interop-0"},
		{name: "second interop call", ordinal: 1, key: "key-1/interop-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newContract()
			caller := c.Action(sampleCall(), origin.UserOrigin())
			served, _, err := c.Serve(caller, "other", tt.ordinal, contract.ContextChain{})
			require.NoError(t, err)
			instance := &fakeInstance{results: []any{witabi.Result[string, wittypes.Error]{Ok: `{"ok":true}`}}}

			got, err := c.Exports(instance).Serve(context.Background(), "iface", "fn", "{}", served)

			require.NoError(t, err)
			require.Equal(t, `{"ok":true}`, got)
			call := instance.calls[0]
			require.Equal(t, "serve", call.export)
			wired := wiredArg(t, call, 3)
			require.Equal(t, wittypes.OriginUser{}, wired.Origin)
			require.Equal(t, "other", *wired.Caller)
			require.Equal(t, tt.key, *wired.IdempotencyKey)
		})
	}
}
