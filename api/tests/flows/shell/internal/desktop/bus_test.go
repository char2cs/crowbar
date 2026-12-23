package desktop_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestBusReportsTheAddressTheDaemonPrinted(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubBus)
	bus, err := desktop.StartBus(context.Background(), os.Args[0], os.Environ())
	require.NoError(t, err)
	require.Equal(t, double.StubBusAddress, bus.Address())
	require.NoError(t, bus.Stop())
}

func checkBusRefusal(
	t *testing.T,
	binary string,
	want error,
) {
	t.Helper()
	_, err := desktop.StartBus(context.Background(), binary, os.Environ())
	require.Error(t, err)
	if want != nil {
		require.ErrorIs(t, err, want)
	}
}

func TestBusRefusals(t *testing.T) {
	tests := []struct {
		name   string
		binary string
		want   error
	}{
		{name: "exits without an address", binary: testkit.Program(t, "true"), want: desktop.ErrBusExited},
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkBusRefusal(t, tc.binary, tc.want)
		})
	}
}

func TestBusGivesUpWhenItsContextEnds(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubHang)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := desktop.StartBus(ctx, os.Args[0], os.Environ())
	require.ErrorIs(t, err, context.Canceled)
}

func TestMain(m *testing.M) {
	double.Dispatch()
	os.Exit(m.Run())
}
