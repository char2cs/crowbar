package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestMcpCall(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[wittypes.ToolOutcome, wittypes.Error]
		want   wittypes.ToolOutcome
		is     error
	}{
		{
			name:   "pending",
			result: witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Ok: wittypes.ToolOutcomePending{Value: "wait-1"}},
			want:   wittypes.ToolOutcomePending{Value: "wait-1"},
		},
		{
			name:   "error",
			result: witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Err: wittypes.ErrorCancelled{}, Failed: true},
			is:     fault.ErrCancelled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built, err := newContract().Event(sampleCall(), "tool")
			require.NoError(t, err)

			got, err := newExports(instance).McpCall(context.Background(), "get_review_scope", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.calls[0]
			require.Equal(t, "mcp-call", call.export)
			require.Equal(t, []any{"get_review_scope", "{}"}, call.args[:2])
		})
	}
}
