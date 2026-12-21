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
	shots := shell.NewScreenshots(os.Args[0], ":"+double.StubDisplay)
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
		{name: "capture prints no image", binary: "/bin/true", wantErr: shell.ErrUnsupportedImage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireRefused(t, shell.NewScreenshots(tc.binary, ""), tc.wantErr)
		})
	}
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
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	driven, stop, err := shell.NewLauncher(config)(ctx, "unix:///engine", home)
	require.NoError(t, err)
	defer func() { require.NoError(t, stop(context.WithoutCancel(ctx))) }()
	require.Eventually(t, func() bool {
		encoded, shotErr := driven.Screenshots.Screenshot(ctx)
		return shotErr == nil && distinctColours(t, encoded) > 1
	}, renderTimeout, renderPoll)
}
