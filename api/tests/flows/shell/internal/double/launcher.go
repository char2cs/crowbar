package double

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	TestPoll    = 5 * time.Millisecond
	TestTimeout = 10 * time.Second

	StubEnv      = "CROWBAR_SHELL_TEST_STUB"
	OrphanEnv    = "CROWBAR_SHELL_TEST_ORPHAN"
	OrphanBinary = "/bin/sleep"
	OrphanAbort  = "abort"
	StubShell    = "shell"
	StubXvfb     = "xvfb"
	StubHang     = "hang"
	StubBus      = "bus"
	StubOwner    = "owner"

	BusPIDEnv = "CROWBAR_SHELL_TEST_BUS_PID"

	StubBusAddress = "unix:path=/stub-bus"
	OpsFile        = "ops.log"
	StartsFile     = "starts.log"
	EnvFile        = "env.log"
	StubDisplay    = "99"
)

func LinesOf(
	tb testing.TB,
	home sandbox.Home,
	name string,
) []string {
	tb.Helper()
	root, err := os.OpenRoot(home.Root)
	if err != nil {
		tb.Fatalf("open %s: %v", home.Root, err)
	}
	content, err := root.ReadFile(name)
	if closeErr := root.Close(); closeErr != nil {
		tb.Fatalf("close %s: %v", home.Root, closeErr)
	}
	if err != nil {
		tb.Fatalf("read %s: %v", name, err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func StubConfig() shell.Config {
	return shell.Config{
		Binary:   os.Args[0],
		DBus:     os.Args[0],
		Keyring:  "/bin/true",
		Env:      map[string]string{StubEnv: StubShell, "GORACE": "atexit_sleep_ms=0"},
		Timeouts: engine.Timeouts{Ready: TestTimeout, Stop: TestTimeout, Poll: TestPoll},
	}
}

func LaunchStub(
	ctx context.Context,
	tb testing.TB,
	config shell.Config,
) (
	desk.Shell,
	sandbox.Home,
	func(context.Context) error,
) {
	tb.Helper()
	home, err := sandbox.NewHome(ctx, tb.TempDir(), testkit.PathsBinary(tb))
	if err != nil {
		tb.Fatalf("new home: %v", err)
	}
	launchCtx, cancel := context.WithTimeout(ctx, TestTimeout)
	defer cancel()
	driven, stop, err := shell.NewLauncher(config)(launchCtx, nil, home)
	if err != nil {
		tb.Fatalf("launch stub shell: %v", err)
	}
	return driven, home, stop
}
