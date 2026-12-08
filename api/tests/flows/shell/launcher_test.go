package shell_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	stubEnv       = "CROWBAR_SHELL_TEST_STUB"
	stubShell     = "shell"
	stubXvfb      = "xvfb"
	stubHang      = "hang"
	opsFile       = "ops.log"
	startsFile    = "starts.log"
	stubDisplay   = "99"
	stubPNGBase64 = "cG5n"
)

func TestMain(m *testing.M) {
	switch os.Getenv(stubEnv) {
	case stubShell:
		runStubShell()
	case stubXvfb:
		runStubXvfb()
	case stubHang:
		select {}
	}
	os.Exit(m.Run())
}

func runStubXvfb() {
	for index, arg := range os.Args {
		if arg != "-displayfd" || index+1 >= len(os.Args) {
			continue
		}
		fd, err := strconv.Atoi(os.Args[index+1])
		if err != nil {
			os.Exit(1)
		}
		if _, err = os.NewFile(uintptr(fd), "displayfd").WriteString(stubDisplay + "\n"); err != nil {
			os.Exit(1)
		}
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	<-stop
	os.Exit(0)
}

func runStubShell() {
	socket := os.Getenv("CROWBAR_DRIVER_SOCKET")
	if err := appendLine(startsFile, "DISPLAY="+os.Getenv("DISPLAY")); err != nil {
		os.Exit(1)
	}
	if err := os.Remove(socket); err != nil && !os.IsNotExist(err) {
		os.Exit(1)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		os.Exit(1)
	}
	for {
		connection, err := listener.Accept()
		if err != nil {
			os.Exit(1)
		}
		go serveStub(connection)
	}
}

func serveStub(
	connection net.Conn,
) {
	scanner := bufio.NewScanner(connection)
	for scanner.Scan() {
		if err := appendLine(opsFile, scanner.Text()); err != nil {
			os.Exit(1)
		}
		var request map[string]any
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			os.Exit(1)
		}
		if _, err := connection.Write([]byte(stubReply(request) + "\n")); err != nil {
			os.Exit(1)
		}
		if request["op"] == "quit" {
			os.Exit(0)
		}
	}
}

func stubReply(
	request map[string]any,
) string {
	id := request["id"]
	switch request["op"] {
	case "pane.query":
		return fmt.Sprintf(`{"id":%v,"status":"elements","elements":[{"name":"Send"}]}`, id)
	case "screenshot":
		return fmt.Sprintf(`{"id":%v,"status":"screenshot","png_base64":%q}`, id, stubPNGBase64)
	case "keys":
		if request["chord"] == "bad" {
			return fmt.Sprintf(`{"id":%v,"status":"error","message":"not a key chord"}`, id)
		}
	}
	return fmt.Sprintf(`{"id":%v,"status":"ok"}`, id)
}

func appendLine(
	name string,
	line string,
) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(line + "\n")
	if closeErr := file.Close(); closeErr != nil {
		return closeErr
	}
	return writeErr
}

func linesOf(
	t *testing.T,
	home engine.Home,
	name string,
) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(home.Root, name))
	require.NoError(t, err)
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func stubConfig() shell.Config {
	return shell.Config{
		Binary:   os.Args[0],
		Env:      map[string]string{stubEnv: stubShell, "GORACE": "atexit_sleep_ms=0"},
		Timeouts: engine.Timeouts{Ready: testTimeout, Stop: testTimeout, Poll: testPoll},
	}
}

func launchStub(
	ctx context.Context,
	t *testing.T,
	config shell.Config,
) (
	variant.Shell,
	engine.Home,
	func(context.Context) error,
) {
	t.Helper()
	home, err := engine.NewHome(t.TempDir())
	require.NoError(t, err)
	launchCtx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	driven, stop, err := shell.NewLauncher(config)(launchCtx, "unix:///engine", home)
	require.NoError(t, err)
	return driven, home, stop
}

func TestLauncherSkipsWhenNoShellBinaryIsConfigured(t *testing.T) {
	home, err := engine.NewHome(t.TempDir())
	require.NoError(t, err)
	_, stop, err := shell.NewLauncher(shell.Config{})(context.Background(), "unix:///x", home)
	require.ErrorIs(t, err, variant.ErrSkipped)
	require.ErrorIs(t, err, variant.ErrNoShell)
	require.Nil(t, stop)
}

func TestLauncherDrivesTheShellThroughItsSocket(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		act  func(driven variant.Shell) error
		want string
	}{
		{name: "key", act: func(s variant.Shell) error { return s.Keys.Key(ctx, "mod+n") }, want: `"chord":"mod+n"`},
		{name: "type", act: func(s variant.Shell) error { return s.Keys.Type(ctx, "hi") }, want: `"text":"hi"`},
		{name: "click", act: func(s variant.Shell) error { return s.Clicks.Click(ctx, "projects-retry", "right", 2) }, want: `"target":"projects-retry"`},
		{name: "right click", act: func(s variant.Shell) error { return s.Clicks.Click(ctx, "row", "right", 0) }, want: `"button":"right"`},
		{name: "drag", act: func(s variant.Shell) error { return s.Drags.Drag(ctx, "row", "tab") }, want: `"from":"row"`},
		{name: "menu", act: func(s variant.Shell) error { return s.Menus.Activate(ctx, []string{"Crowbar", "Quit Crowbar"}) }, want: `"path":["Crowbar","Quit Crowbar"]`},
		{name: "paste text", act: func(s variant.Shell) error { return s.Paste.SetText(ctx, "hi") }, want: `"op":"clipboard.set"`},
		{name: "clock", act: func(s variant.Shell) error { return s.Clock.Advance(ctx, 1500*time.Millisecond) }, want: `"millis":1500`},
		{name: "eval", act: func(s variant.Shell) error { return s.Panes.Eval(ctx, "Send", "1+1") }, want: `"script":"1+1"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := stubConfig()
			config.Pane = "p1"
			driven, home, stop := launchStub(ctx, t, config)
			require.NoError(t, tc.act(driven))
			require.NoError(t, stop(ctx))
			ops := linesOf(t, home, opsFile)
			require.Contains(t, ops[len(ops)-2], tc.want)
			require.Contains(t, ops[len(ops)-1], `"op":"quit"`)
		})
	}
}

func TestLauncherReadsPanesAndScreenshots(t *testing.T) {
	ctx := context.Background()
	driven, _, stop := launchStub(ctx, t, stubConfig())
	elements, err := driven.Panes.Query(ctx, "Send")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"Send"}]`, elements)
	png, err := driven.Screenshots.Screenshot(ctx)
	require.NoError(t, err)
	require.Equal(t, "png", string(png))
	require.ErrorContains(t, driven.Keys.Key(ctx, "bad"), "not a key chord")
	require.NoError(t, stop(ctx))
}

func TestLauncherReportsAShellThatExitsBeforeItIsReady(t *testing.T) {
	home, err := engine.NewHome(t.TempDir())
	require.NoError(t, err)
	config := stubConfig()
	config.Binary = "/bin/true"
	_, _, err = shell.NewLauncher(config)(context.Background(), "unix:///x", home)
	require.ErrorIs(t, err, shell.ErrExitedEarly)
}

func TestLauncherStartsTheVirtualDisplayForTheShell(t *testing.T) {
	ctx := context.Background()
	t.Setenv(stubEnv, stubXvfb)
	config := stubConfig()
	config.Xvfb = os.Args[0]
	driven, home, stop := launchStub(ctx, t, config)
	require.NoError(t, stop(ctx))
	require.NotNil(t, driven.Keys)
	require.Equal(t, []string{"DISPLAY=:" + stubDisplay}, linesOf(t, home, startsFile))
}

func TestLauncherReportsAVirtualDisplayThatCannotStart(t *testing.T) {
	home, err := engine.NewHome(t.TempDir())
	require.NoError(t, err)
	config := stubConfig()
	config.Xvfb = filepath.Join(t.TempDir(), "missing")
	_, _, err = shell.NewLauncher(config)(context.Background(), "unix:///x", home)
	require.Error(t, err)
}
