package host

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func echoHost(
	t *testing.T,
) *Host {
	t.Helper()
	instances, _ := newEchoPool()
	closeAfter(t, instances)
	return &Host{Pool: instances}
}

func TestHosts_Ensure(t *testing.T) {
	failure := errors.New("cannot start")
	tests := []struct {
		name       string
		build      func(t *testing.T, builds *int) func() (*Host, error)
		wantErr    error
		wantBuilds int
	}{
		{"builds a missing host once", func(
			t *testing.T,
			builds *int,
		) func() (*Host, error) {
			t.Helper()
			return func() (
				*Host,
				error,
			) {
				*builds++
				return echoHost(t), nil
			}
		}, nil, 1},
		{"reports a host that cannot start and keeps none", func(
			t *testing.T,
			builds *int,
		) func() (*Host, error) {
			t.Helper()
			return func() (
				*Host,
				error,
			) {
				*builds++
				return nil, failure
			}
		}, failure, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := newHostTable()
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
	held := newHostTable()
	_, err := held.Ensure("demo", func() (
		*Host,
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
	held := newHostTable()
	for _, id := range []extension.ID{"one", "two"} {
		_, err := held.Ensure(id, func() (
			*Host,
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
	held := newHostTable()
	running := echoHost(t)
	_, err := held.Ensure("demo", func() (
		*Host,
		error,
	) {
		return running, nil
	})
	require.NoError(t, err)
	_, err = running.Pool.Caller.Call(context.Background(), pool.Demand{Lane: pool.User, Kind: "act"}, "action")
	require.NoError(t, err)

	instances, memory := held.Usage("demo")
	absentInstances, absentMemory := held.Usage("absent")

	require.Equal(t, 1, instances)
	require.Equal(t, uint64(512), memory)
	require.Zero(t, absentInstances)
	require.Zero(t, absentMemory)
}

func TestHosts_FailCall(t *testing.T) {
	held := newHostTable()
	_, err := held.Ensure("demo", func() (
		*Host,
		error,
	) {
		return echoHost(t), nil
	})
	require.NoError(t, err)

	err = held.FailCall(context.Background(), "trace-1", fault.Failed{Reason: "gone"})

	require.ErrorIs(t, err, fault.ErrNotFound)
}
