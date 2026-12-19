package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestOnEvent(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.Unit, runtime.Error]
		is     error
	}{
		{name: "acknowledged", result: runtime.Result[runtime.Unit, runtime.Error]{}},
		{
			name:   "denied counts as an error to the caller",
			result: runtime.Result[runtime.Unit, runtime.Error]{Err: runtime.ErrorTimeout{}, Failed: true},
			is:     model.ErrTimeout,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built, err := newContract().Event(sampleCall(), "fs.changed")
			require.NoError(t, err)

			err = newExports(instance).OnEvent(context.Background(), "evt-1", "fs.changed", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.calls, 1)
			call := instance.calls[0]
			require.Equal(t, "on-event", call.export)
			require.Equal(t, []any{"evt-1", "fs.changed", "{}"}, call.args[:3])
			require.Equal(t, runtime.OriginEvent{Value: "fs.changed"}, wiredArg(t, call, 3).Origin)
			require.Equal(t, origin.KindEvent, call.bound.Origin.Kind())
		})
	}
}
