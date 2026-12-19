package starter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/starter"
)

func TestStubEngineHealthAnswersTheFirstProbeThenTheConfiguredError(t *testing.T) {
	errHealth := errors.New("unhealthy")
	stub := &starter.StubEngine{Addr: "unix:///x", HealthErr: errHealth}
	require.NoError(t, stub.WaitHealthy(context.Background()))
	require.ErrorIs(t, stub.WaitHealthy(context.Background()), errHealth)
	require.Equal(t, 2, stub.Probes)
	require.Equal(t, "unix:///x", stub.Address())
	require.Equal(t, 1, stub.PID())
}

func TestStubEngineStopRecordsAndReturnsTheConfiguredError(t *testing.T) {
	errStop := errors.New("stuck")
	stub := &starter.StubEngine{StopErr: errStop}
	require.ErrorIs(t, stub.Stop(context.Background()), errStop)
	require.True(t, stub.Stopped)
}
