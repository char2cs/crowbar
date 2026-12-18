package extension

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestPoolInstance_Call(t *testing.T) {
	instances, calls := newEchoPool()
	closeAfter(t, instances)
	var observed []domain.ExtensionID
	around := func(
		ctx context.Context,
		id domain.ExtensionID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		[]any,
		error,
	) {
		observed = append(observed, id)
		return invoke(ctx)
	}
	instance := host.Instance{Id: "demo", Instances: instances, Route: host.CallRoute(pool.User), Run: around}

	results, err := instance.Call(context.Background(), "action", "a")

	require.NoError(t, err)
	require.Equal(t, []any{"action"}, results)
	require.Equal(t, []string{"action"}, *calls)
	require.Equal(t, []domain.ExtensionID{"demo"}, observed)
}

func TestPoolInstance_Usage(t *testing.T) {
	instances, _ := newEchoPool()
	closeAfter(t, instances)
	instance := host.Instance{Id: "demo", Instances: instances, Route: host.CallRoute(pool.User)}
	tests := []struct {
		name    string
		prepare func(t *testing.T)
		want    runtime.Usage
	}{
		{"nothing is held before the first call", func(t *testing.T) {
			t.Helper()
		}, runtime.Usage{}},
		{"an open instance is held and counted", func(t *testing.T) {
			t.Helper()
			_, err := instances.Call(context.Background(), pool.User, "action")
			require.NoError(t, err)
		}, runtime.Usage{Held: true, Memory: 512}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.prepare(t)

			require.Equal(t, tt.want, instance.Usage())
		})
	}
}

func TestPoolInstance_Close(t *testing.T) {
	instances, _ := newEchoPool()
	instance := host.Instance{Id: "demo", Instances: instances, Route: host.CallRoute(pool.User)}

	require.NoError(t, instance.Close(context.Background()))

	_, err := instances.Call(context.Background(), pool.User, "action")
	require.Error(t, err)
}
