package computer_test

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/computer"
)

func TestSystemNamesThisComputer(t *testing.T) {
	name := computer.System(context.Background())

	assert.NotEmpty(t, name)
	assert.NotContains(t, name, ".local")
}

func TestSystemLocalIsANameInTheLocalNetworkOrNone(t *testing.T) {
	name := computer.SystemLocal(context.Background())

	assert.True(t, name == "" || strings.HasSuffix(name, ".local"), name)
}

func TestSystemLocalGivesUpOnASilentBusWhenItsContextEnds(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux asks a bus for the name")
	}
	dir, err := os.MkdirTemp("", "bus")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "silent")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", "unix:path="+socket)
	ctx, cancel := context.WithCancel(t.Context())
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			accepted <- conn
		}
		cancel()
	}()
	t.Cleanup(func() { _ = listener.Close() })

	name := computer.SystemLocal(ctx)

	assert.Empty(t, name)
	require.NoError(t, (<-accepted).Close())
}
