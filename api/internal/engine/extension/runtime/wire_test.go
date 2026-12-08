package runtime_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestWireTypesCarryAnActionCall(t *testing.T) {
	cases := []struct {
		name   string
		origin runtime.Origin
		id     string
		want   string
	}{
		{name: "user origin", origin: runtime.OriginUser{}, id: "ping", want: pingResult},
		{name: "event origin", origin: runtime.OriginEvent{Value: "fs.changed"}, id: "ping", want: pingResult},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			instance := liveInstance(ctx, t)
			value := runtime.Context{SpaceId: testSpace, Origin: tc.origin}
			results, err := instance.Call(ctx, "action", tc.id, value, "")
			require.NoError(t, err)
			result, isAction := results[0].(runtime.Result[runtime.ActionResult, runtime.Error])
			require.True(t, isAction)
			require.False(t, result.Failed)
			require.Equal(t, tc.want, result.Ok.Value)
		})
	}
}
