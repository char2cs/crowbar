package extension

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func echoHost(
	t *testing.T,
) *host.Host {
	t.Helper()
	instances, _ := newEchoPool()
	closeAfter(t, instances)
	return &host.Host{Pool: instances}
}

func TestHosts_Ensure(t *testing.T) {
	failure := errors.New("cannot start")
	tests := []struct {
		name       string
		build      func(t *testing.T, builds *int) func() (*host.Host, error)
		wantErr    error
		wantBuilds int
	}{
		{"builds a missing host once", func(
			t *testing.T,
			builds *int,
		) func() (*host.Host, error) {
			t.Helper()
			return func() (
				*host.Host,
				error,
			) {
				*builds++
				return echoHost(t), nil
			}
		}, nil, 1},
		{"reports a host that cannot start and keeps none", func(
			t *testing.T,
			builds *int,
		) func() (*host.Host, error) {
			t.Helper()
			return func() (
				*host.Host,
				error,
			) {
				*builds++
				return nil, failure
			}
		}, failure, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := host.NewTable()
			builds := 0
			build := tt.build(t, &builds)

			_, err := held.Ensure("demo", build)
			_, again := held.Ensure("demo", build)

			require.ErrorIs(t, err, tt.wantErr)
			require.ErrorIs(t, again, tt.wantErr)
			require.Equal(t, tt.wantBuilds, builds)
		})
	}
}

func TestHosts_Take(t *testing.T) {
	held := host.NewTable()
	_, err := held.Ensure("demo", func() (
		*host.Host,
		error,
	) {
		return echoHost(t), nil
	})
	require.NoError(t, err)

	_, found := held.Take("demo")
	_, foundAgain := held.Take("demo")

	require.True(t, found)
	require.False(t, foundAgain)
}

func TestHosts_TakeAll(t *testing.T) {
	held := host.NewTable()
	for _, id := range []domain.ExtensionID{"one", "two"} {
		_, err := held.Ensure(id, func() (
			*host.Host,
			error,
		) {
			return echoHost(t), nil
		})
		require.NoError(t, err)
	}

	taken := held.TakeAll()

	require.Len(t, taken, 2)
	require.Empty(t, held.TakeAll())
}

func TestHosts_Usage(t *testing.T) {
	held := host.NewTable()
	running := echoHost(t)
	_, err := held.Ensure("demo", func() (
		*host.Host,
		error,
	) {
		return running, nil
	})
	require.NoError(t, err)
	_, err = running.Pool.Call(context.Background(), pool.User, "action")
	require.NoError(t, err)

	instances, memory := held.Usage("demo")
	absentInstances, absentMemory := held.Usage("absent")

	require.Equal(t, 1, instances)
	require.Equal(t, uint64(512), memory)
	require.Zero(t, absentInstances)
	require.Zero(t, absentMemory)
}

func TestHosts_FailCall(t *testing.T) {
	held := host.NewTable()
	_, err := held.Ensure("demo", func() (
		*host.Host,
		error,
	) {
		return echoHost(t), nil
	})
	require.NoError(t, err)

	err = held.FailCall(context.Background(), "trace-1", "gone")

	require.ErrorIs(t, err, model.ErrNotFound)
}
