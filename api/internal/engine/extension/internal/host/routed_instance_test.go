package host

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

func TestPoolInstance_Call(t *testing.T) {
	instances, calls := newEchoPool()
	closeAfter(t, instances)
	var observed []extension.ID
	around := func(
		ctx context.Context,
		id extension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		[]any,
		error,
	) {
		observed = append(observed, id)
		return invoke(ctx)
	}
	instance := routedInstance{id: "demo", instances: instances, route: CallRoute(pool.Demand{Lane: pool.User, Kind: "act"}), run: around}

	results, err := instance.Call(context.Background(), "action", "a")

	require.NoError(t, err)
	require.Equal(t, []any{"action"}, results)
	require.Equal(t, []string{"action"}, *calls)
	require.Equal(t, []extension.ID{"demo"}, observed)
}

func TestPoolInstance_Usage(t *testing.T) {
	instances, _ := newEchoPool()
	closeAfter(t, instances)
	instance := routedInstance{id: "demo", instances: instances, route: CallRoute(pool.Demand{Lane: pool.User, Kind: "act"})}
	tests := []struct {
		name    string
		prepare func(t *testing.T)
		want    guest.Usage
	}{
		{"nothing is held before the first call", func(t *testing.T) {
			t.Helper()
		}, guest.Usage{}},
		{"an open instance is held and counted", func(t *testing.T) {
			t.Helper()
			_, err := instances.Caller.Call(context.Background(), pool.Demand{Lane: pool.User, Kind: "act"}, "action")
			require.NoError(t, err)
		}, guest.Usage{Held: true, Memory: 512}},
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
	instance := routedInstance{id: "demo", instances: instances, route: CallRoute(pool.Demand{Lane: pool.User, Kind: "act"})}

	require.NoError(t, instance.Close(context.Background()))

	_, err := instances.Caller.Call(context.Background(), pool.Demand{Lane: pool.User, Kind: "act"}, "action")
	require.Error(t, err)
}
