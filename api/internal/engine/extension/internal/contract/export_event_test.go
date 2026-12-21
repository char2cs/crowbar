package contract_test

import (
	"context"
	"testing"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestOnEvent(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[witabi.Unit, wittypes.Error]
		is     error
	}{
		{name: "acknowledged", result: witabi.Result[witabi.Unit, wittypes.Error]{}},
		{
			name:   "denied counts as an error to the caller",
			result: witabi.Result[witabi.Unit, wittypes.Error]{Err: wittypes.ErrorTimeout{}, Failed: true},
			is:     fault.ErrTimeout,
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
			require.Equal(t, wittypes.OriginEvent{Value: "fs.changed"}, wiredArg(t, call, 3).Origin)
			require.Equal(t, origin.KindEvent, call.bound.Origin.Kind())
		})
	}
}
