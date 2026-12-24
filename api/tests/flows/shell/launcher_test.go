package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestMain(m *testing.M) {
	double.Dispatch()
	os.Exit(m.Run())
}

func TestLauncherSkipsWhenNoShellBinaryIsConfigured(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	_, stop, err := shell.NewLauncher(shell.Config{})(context.Background(), nil, home)
	require.ErrorIs(t, err, verdict.ErrSkipped)
	require.ErrorIs(t, err, desk.ErrNoShell)
	require.Nil(t, stop)
}

func TestLauncherDrivesTheShellThroughItsSocket(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		act  func(driven desk.Shell) error
		want string
	}{
		{name: "key", act: func(s desk.Shell) error { return s.Keys.Key(ctx, "mod+n") }, want: `"chord":"mod+n"`},
		{name: "type", act: func(s desk.Shell) error { return s.Keys.Type(ctx, "hi") }, want: `"text":"hi"`},
		{name: "click", act: func(s desk.Shell) error { return s.Clicks.Click(ctx, "projects-retry", "right", 2) }, want: `"target":"projects-retry"`},
		{name: "right click", act: func(s desk.Shell) error { return s.Clicks.Click(ctx, "row", "right", 0) }, want: `"button":"right"`},
		{name: "drag", act: func(s desk.Shell) error { return s.Drags.Drag(ctx, "row", "tab") }, want: `"from":"row"`},
		{name: "menu", act: func(s desk.Shell) error { return s.Menus.Activate(ctx, []string{"Crowbar", "Quit Crowbar"}) }, want: `"path":["Crowbar","Quit Crowbar"]`},
		{name: "paste text", act: func(s desk.Shell) error { return s.Paste.SetText(ctx, "hi") }, want: `"op":"clipboard.set"`},
		{name: "clock", act: func(s desk.Shell) error { return s.Clock.Advance(ctx, 1500*time.Millisecond) }, want: `"millis":1500`},
		{name: "eval", act: func(s desk.Shell) error {
			_, err := s.Panes.Eval(ctx, "Send", "1+1")
			return err
		}, want: `"script":"1+1"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := double.StubConfig()
			config.Pane = "p1"
			driven, home, stop := double.LaunchStub(ctx, t, config)
			require.NoError(t, tc.act(driven))
			require.NoError(t, stop(ctx))
			ops := double.LinesOf(t, home, double.OpsFile)
			require.Contains(t, ops[len(ops)-2], tc.want)
			require.Contains(t, ops[len(ops)-1], `"op":"quit"`)
		})
	}
}

func TestLauncherReadsPanes(t *testing.T) {
	ctx := context.Background()
	config := double.StubConfig()
	config.Pane = "p1"
	driven, _, stop := double.LaunchStub(ctx, t, config)
	elements, err := driven.Panes.Query(ctx, "Send")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"Send"}]`, elements)
	require.ErrorContains(t, driven.Keys.Key(ctx, "bad"), "not a key chord")
	require.NoError(t, stop(ctx))
}

func TestLauncherReportsAShellThatExitsBeforeItIsReady(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.Binary = testkit.Program(t, "true")
	_, _, err = shell.NewLauncher(config)(context.Background(), nil, home)
	require.ErrorIs(t, err, shell.ErrExitedEarly)
}

func TestLauncherStartsTheVirtualDisplayForTheShell(t *testing.T) {
	ctx := context.Background()
	t.Setenv("PATH", t.TempDir())
	t.Setenv(double.StubEnv, double.StubXvfb)
	config := double.StubConfig()
	config.Xvfb = os.Args[0]
	driven, home, stop := double.LaunchStub(ctx, t, config)
	require.NoError(t, stop(ctx))
	require.NotNil(t, driven.Keys)
	require.Equal(t, []string{"DISPLAY=:" + double.StubDisplay + " BUS=" + double.StubBusAddress}, double.LinesOf(t, home, double.StartsFile))
}

func TestLauncherReportsAVirtualDisplayThatCannotStart(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.Xvfb = filepath.Join(t.TempDir(), "missing")
	_, _, err = shell.NewLauncher(config)(context.Background(), nil, home)
	require.Error(t, err)
}

func TestLauncherStartsTheWindowManagerAndCapturesTheRoot(t *testing.T) {
	ctx := context.Background()
	t.Setenv(double.StubEnv, double.StubXvfb)
	config := double.StubConfig()
	config.Xvfb = os.Args[0]
	config.WM = os.Args[0]
	config.Xprop = os.Args[0]
	config.Xwd = os.Args[0]
	driven, _, stop := double.LaunchStub(ctx, t, config)
	encoded, err := driven.Screenshots.Screenshot(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, encoded)
	require.NoError(t, stop(ctx))
}

func TestLauncherDefaultsTheWindowManagerToTheOneOnThePath(t *testing.T) {
	bin := t.TempDir()
	for _, tool := range []string{"xfwm4", "xprop", "xwd"} {
		require.NoError(t, os.Symlink(os.Args[0], filepath.Join(bin, tool)))
	}
	t.Setenv("PATH", bin)
	t.Setenv(double.StubEnv, double.StubXvfb)
	config := double.StubConfig()
	config.Xvfb = os.Args[0]
	driven, _, stop := double.LaunchStub(context.Background(), t, config)
	encoded, err := driven.Screenshots.Screenshot(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, encoded)
	require.NoError(t, stop(context.Background()))
}

func TestLauncherReportsAWindowManagerThatCannotStart(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubXvfb)
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.Xvfb = os.Args[0]
	config.WM = filepath.Join(t.TempDir(), "missing")
	config.Xprop = testkit.Program(t, "false")
	_, _, err = shell.NewLauncher(config)(context.Background(), nil, home)
	require.Error(t, err)
}

func launchedOnPath(
	t *testing.T,
	bin string,
) desk.Shell {
	t.Helper()
	t.Setenv("PATH", bin)
	driven, _, stop := double.LaunchStub(context.Background(), t, double.StubConfig())
	require.NoError(t, stop(context.Background()))
	return driven
}

func TestLauncherFindsTheCaptureToolOnThePath(t *testing.T) {
	bin := t.TempDir()
	require.NoError(t, os.Symlink(os.Args[0], filepath.Join(bin, "xwd")))
	require.NotNil(t, launchedOnPath(t, bin).Screenshots)
}

func TestLauncherHasNoScreenshotsWithoutACaptureTool(t *testing.T) {
	require.Nil(t, launchedOnPath(t, t.TempDir()).Screenshots)
}

func TestLauncherGivesTheShellItsOwnSessionBus(t *testing.T) {
	ctx := context.Background()
	t.Setenv(double.StubEnv, double.StubBus)
	config := double.StubConfig()
	config.DBus = os.Args[0]
	_, home, stop := double.LaunchStub(ctx, t, config)
	require.NoError(t, stop(ctx))
	require.Equal(t, []string{"DISPLAY= BUS=" + double.StubBusAddress}, double.LinesOf(t, home, double.StartsFile))
}

func TestLauncherReportsASessionBusThatCannotStart(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.DBus = filepath.Join(t.TempDir(), "missing")
	_, _, err = shell.NewLauncher(config)(context.Background(), nil, home)
	require.Error(t, err)
}

func TestLauncherRefusesToStartTheShellWithoutASessionBus(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.DBus = ""
	_, _, err = shell.NewLauncher(config)(context.Background(), nil, home)
	require.ErrorIs(t, err, shell.ErrNoBus)
	require.ErrorIs(t, err, verdict.ErrSkipped)
}
