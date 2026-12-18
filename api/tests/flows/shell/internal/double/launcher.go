package double

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	StubEnv   = "CROWBAR_SHELL_TEST_STUB"
	StubShell = "shell"
	StubXvfb  = "xvfb"
	StubHang  = "hang"
	StubBus   = "bus"
	StubOwner = "owner"

	BusPIDEnv = "CROWBAR_SHELL_TEST_BUS_PID"

	StubBusAddress = "unix:path=/stub-bus"
	OpsFile        = "ops.log"
	StartsFile     = "starts.log"
	StubDisplay    = "99"
)

func LinesOf(
	t *testing.T,
	home engine.Home,
	name string,
) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(home.Root, name))
	require.NoError(t, err)
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func StubConfig() shell.Config {
	return shell.Config{
		Binary:   os.Args[0],
		DBus:     os.Args[0],
		Env:      map[string]string{StubEnv: StubShell, "GORACE": "atexit_sleep_ms=0"},
		Timeouts: engine.Timeouts{Ready: TestTimeout, Stop: TestTimeout, Poll: TestPoll},
	}
}

func LaunchStub(
	ctx context.Context,
	t *testing.T,
	config shell.Config,
) (
	desk.Shell,
	engine.Home,
	func(context.Context) error,
) {
	t.Helper()
	home, err := engine.NewHome(t.TempDir())
	require.NoError(t, err)
	launchCtx, cancel := context.WithTimeout(ctx, TestTimeout)
	defer cancel()
	driven, stop, err := shell.NewLauncher(config)(launchCtx, "unix:///engine", home)
	require.NoError(t, err)
	return driven, home, stop
}
