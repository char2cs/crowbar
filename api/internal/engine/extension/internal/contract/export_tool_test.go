package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestMcpCall(t *testing.T) {
	tests := []struct {
		name   string
		result wit.Result[wit.ToolOutcome, wit.Error]
		want   wit.ToolOutcome
		is     error
	}{
		{
			name:   "pending",
			result: wit.Result[wit.ToolOutcome, wit.Error]{Ok: wit.ToolOutcomePending{Value: "wait-1"}},
			want:   wit.ToolOutcomePending{Value: "wait-1"},
		},
		{
			name:   "error",
			result: wit.Result[wit.ToolOutcome, wit.Error]{Err: wit.ErrorCancelled{}, Failed: true},
			is:     model.ErrCancelled,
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
