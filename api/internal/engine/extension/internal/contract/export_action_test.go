package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestAction(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[wittypes.ActionResult, wittypes.Error]
		want   wittypes.ActionResult
		is     error
	}{
		{
			name:   "value",
			result: witabi.Result[wittypes.ActionResult, wittypes.Error]{Ok: wittypes.ActionResult{Value: "done"}},
			want:   wittypes.ActionResult{Value: "done"},
		},
		{
			name:   "error",
			result: witabi.Result[wittypes.ActionResult, wittypes.Error]{Err: wittypes.ErrorFull{}, Failed: true},
			is:     ceiling.ErrFull,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built := userContext(t)

			got, err := newExports(instance).Action(context.Background(), "git.merge", built, `{"a":1}`)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.calls[0]
			require.Equal(t, "action", call.export)
			require.Equal(t, "git.merge", call.args[0])
			require.Equal(t, wittypes.OriginUser{}, wiredArg(t, call, 1).Origin)
			require.Equal(t, `{"a":1}`, call.args[2])
		})
	}
}
