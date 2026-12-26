package shell_test

import (
	"bytes"
	"context"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestScreenshotsEncodeTheRootAsPng(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubXvfb)
	shots := shell.NewScreenshots(os.Args[0], "", ":"+double.StubDisplay)
	encoded, err := shots.Screenshot(context.Background())
	require.NoError(t, err)
	decoded, err := png.Decode(bytes.NewReader(encoded))
	require.NoError(t, err)
	require.Equal(t, 2, decoded.Bounds().Dx())
	require.Equal(t, color.RGBAModel.Convert(color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}), decoded.At(0, 0))
	require.Equal(t, color.RGBAModel.Convert(color.RGBA{R: 0xa0, G: 0xb0, B: 0xc0, A: 0xff}), decoded.At(1, 0))
}

func TestScreenshotsRefusals(t *testing.T) {
	tests := []struct {
		name    string
		binary  string
		wantErr error
	}{
		{name: "capture tool missing", binary: filepath.Join(t.TempDir(), "missing"), wantErr: fs.ErrNotExist},
		{name: "capture prints no image", binary: testkit.Program(t, "true"), wantErr: shell.ErrUnsupportedImage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireRefused(t, shell.NewScreenshots(tc.binary, "", ""), tc.wantErr)
		})
	}
}

const (
	wmCheck     = "_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x200001"
	wmAbsent    = "_NET_SUPPORTING_WM_CHECK:  not found."
	twoWindows  = "_NET_CLIENT_LIST(WINDOW): window id # 0x400003, 0x600007"
	oneStranger = "_NET_CLIENT_LIST(WINDOW): window id # 0x600007"
)

func windowProbe(
	t *testing.T,
	root string,
	clients string,
) string {
	t.Helper()
	return script(t, `case "$*" in
*_NET_SUPPORTING_WM_CHECK*) echo '`+root+`';;
*_NET_CLIENT_LIST*) echo '`+clients+`';;
*"0x400003 WM_CLASS"*) echo 'WM_CLASS(STRING) = "Crowbar", "Crowbar"';;
*) echo 'WM_CLASS(STRING) = "xterm", "XTerm"';;
esac
`)
}

func TestScreenshotsCaptureTheAppWindow(t *testing.T) {
	tests := []struct {
		name    string
		root    string
		clients string
		want    string
		wantErr error
	}{
		{name: "the app window under a window manager", root: wmCheck, clients: twoWindows, want: "-id 0x400003 -silent -display :99\n"},
		{name: "the root without a window manager", root: wmAbsent, want: "-root -silent -display :99\n"},
		{name: "no app window to capture", root: wmCheck, clients: oneStranger, wantErr: shell.ErrNoAppWindow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(double.StubEnv, double.StubXvfb)
			seen := filepath.Join(t.TempDir(), "xwd.args")
			xwd := script(t, `echo "$*" > `+seen+`
exec `+os.Args[0]+` -silent
`)
			shots := shell.NewScreenshots(xwd, windowProbe(t, tc.root, tc.clients), ":"+double.StubDisplay)
			encoded, err := shots.Screenshot(context.Background())
			require.ErrorIs(t, err, tc.wantErr)
			requireCaptured(t, seen, tc.want, encoded)
		})
	}
}

func requireCaptured(
	t *testing.T,
	seen string,
	want string,
	encoded []byte,
) {
	t.Helper()
	if want == "" {
		require.NoFileExists(t, seen)
		return
	}
	got, err := os.ReadFile(filepath.Clean(seen))
	require.NoError(t, err)
	require.Equal(t, want, string(got))
	_, err = png.Decode(bytes.NewReader(encoded))
	require.NoError(t, err)
}

func TestScreenshotsReportAFailingWindowProbe(t *testing.T) {
	shots := shell.NewScreenshots(testkit.Program(t, "true"), testkit.Program(t, "false"), ":"+double.StubDisplay)
	_, err := shots.Screenshot(context.Background())
	require.ErrorContains(t, err, "window manager")
}

func requireRefused(
	t *testing.T,
	shots shell.Screenshots,
	wantErr error,
) {
	t.Helper()
	_, err := shots.Screenshot(context.Background())
	require.ErrorIs(t, err, wantErr)
}

const (
	renderTimeout = 60 * time.Second
	renderPoll    = 250 * time.Millisecond
)

func distinctColours(
	t *testing.T,
	encoded []byte,
) int {
	t.Helper()
	decoded, err := png.Decode(bytes.NewReader(encoded))
	require.NoError(t, err)
	seen := map[color.Color]struct{}{}
	for y := range decoded.Bounds().Dy() {
		for x := range decoded.Bounds().Dx() {
			seen[decoded.At(x, y)] = struct{}{}
		}
	}
	return len(seen)
}

func TestRunningShellScreenshotIsNotUniform(t *testing.T) {
	config := shell.ConfigFromEnv(os.Getenv, daemon.Binary{Path: os.Getenv("CROWBAR_FLOWS_BIN")}, engine.Timeouts{Ready: renderTimeout, Stop: renderTimeout, Poll: double.TestPoll})
	if slices.Contains([]string{config.Binary, config.Xvfb, config.APIBinary}, "") {
		t.Skip("set the shell, display and crowbar binaries to render the real shell")
	}
	ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
	defer cancel()
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	driven, stop, err := shell.NewLauncher(config)(ctx, nil, home)
	require.NoError(t, err)
	defer func() { require.NoError(t, stop(context.WithoutCancel(ctx))) }()
	require.Eventually(t, func() bool {
		encoded, shotErr := driven.Screenshots.Screenshot(ctx)
		return shotErr == nil && distinctColours(t, encoded) > 1
	}, renderTimeout, renderPoll)
}
