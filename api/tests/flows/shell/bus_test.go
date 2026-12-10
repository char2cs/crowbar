package shell_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestBusReportsTheAddressTheDaemonPrinted(t *testing.T) {
	t.Setenv(stubEnv, stubBus)
	bus, err := shell.StartBus(context.Background(), os.Args[0])
	require.NoError(t, err)
	require.Equal(t, stubBusAddress, bus.Address())
	require.NoError(t, bus.Stop())
}

func checkBusRefusal(
	t *testing.T,
	binary string,
	want error,
) {
	t.Helper()
	_, err := shell.StartBus(context.Background(), binary)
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
		{name: "exits without an address", binary: "/bin/true", want: shell.ErrBusExited},
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkBusRefusal(t, tc.binary, tc.want)
		})
	}
}

func TestBusGivesUpWhenItsContextEnds(t *testing.T) {
	t.Setenv(stubEnv, stubHang)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := shell.StartBus(ctx, os.Args[0])
	require.ErrorIs(t, err, context.Canceled)
}

func runBusOwner() {
	runtime.LockOSThread()
	if err := os.Setenv(stubEnv, ""); err != nil {
		os.Exit(1)
	}
	bus, err := shell.StartBus(context.Background(), os.Args[0])
	if err != nil {
		os.Exit(1)
	}
	fmt.Println(bus.Address())
	select {}
}
