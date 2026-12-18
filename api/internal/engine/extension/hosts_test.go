package extension

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func echoHost(
	t *testing.T,
) *host {
	t.Helper()
	instances, _ := newEchoPool()
	closeAfter(t, instances)
	return &host{pool: instances}
}

func TestHosts_Ensure(t *testing.T) {
	failure := errors.New("cannot start")
	tests := []struct {
		name       string
		build      func(t *testing.T, builds *int) func() (*host, error)
		wantErr    error
		wantBuilds int
	}{
		{"builds a missing host once", func(
			t *testing.T,
			builds *int,
		) func() (*host, error) {
			t.Helper()
			return func() (
				*host,
				error,
			) {
				*builds++
				return echoHost(t), nil
			}
		}, nil, 1},
		{"reports a host that cannot start and keeps none", func(
			t *testing.T,
			builds *int,
		) func() (*host, error) {
			t.Helper()
			return func() (
				*host,
				error,
			) {
				*builds++
				return nil, failure
			}
		}, failure, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := newHosts()
			builds := 0
			build := tt.build(t, &builds)

			_, err := held.ensure("demo", build)
			_, again := held.ensure("demo", build)

			require.ErrorIs(t, err, tt.wantErr)
			require.ErrorIs(t, again, tt.wantErr)
			require.Equal(t, tt.wantBuilds, builds)
		})
	}
}

func TestHosts_Take(t *testing.T) {
	held := newHosts()
	_, err := held.ensure("demo", func() (
		*host,
		error,
	) {
		return echoHost(t), nil
	})
	require.NoError(t, err)

	_, found := held.take("demo")
	_, foundAgain := held.take("demo")

	require.True(t, found)
	require.False(t, foundAgain)
}

func TestHosts_TakeAll(t *testing.T) {
	held := newHosts()
	for _, id := range []domain.ExtensionID{"one", "two"} {
		_, err := held.ensure(id, func() (
			*host,
			error,
		) {
			return echoHost(t), nil
		})
		require.NoError(t, err)
	}

	taken := held.takeAll()

	require.Len(t, taken, 2)
	require.Empty(t, held.takeAll())
}

func TestHosts_Usage(t *testing.T) {
	held := newHosts()
	running := echoHost(t)
	_, err := held.ensure("demo", func() (
		*host,
		error,
	) {
		return running, nil
	})
	require.NoError(t, err)
	_, err = running.pool.Call(context.Background(), pool.User, "action")
	require.NoError(t, err)

	instances, memory := held.usage("demo")
	absentInstances, absentMemory := held.usage("absent")

	require.Equal(t, 1, instances)
	require.Equal(t, uint64(512), memory)
	require.Zero(t, absentInstances)
	require.Zero(t, absentMemory)
}

func TestHosts_FailCall(t *testing.T) {
	held := newHosts()
	_, err := held.ensure("demo", func() (
		*host,
		error,
	) {
		return echoHost(t), nil
	})
	require.NoError(t, err)

	err = held.FailCall(context.Background(), "trace-1", "gone")

	require.ErrorIs(t, err, fault.ErrNotFound)
}
