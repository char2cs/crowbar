package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestAction(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.ActionResult, runtime.Error]
		want   runtime.ActionResult
		is     error
	}{
		{
			name:   "value",
			result: runtime.Result[runtime.ActionResult, runtime.Error]{Ok: runtime.ActionResult{Value: "done"}},
			want:   runtime.ActionResult{Value: "done"},
		},
		{
			name:   "error",
			result: runtime.Result[runtime.ActionResult, runtime.Error]{Err: runtime.ErrorFull{}, Failed: true},
			is:     model.ErrFull,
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
			require.Equal(t, runtime.OriginUser{}, wiredArg(t, call, 1).Origin)
			require.Equal(t, `{"a":1}`, call.args[2])
		})
	}
}
