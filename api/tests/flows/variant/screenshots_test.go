package variant_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type stillShot struct {
	png []byte
	err error
}

func (s stillShot) Screenshot(
	context.Context,
) (
	[]byte,
	error,
) {
	return s.png, s.err
}

func (s stillShot) launch(
	context.Context,
	string,
	sandbox.Home,
) (
	variant.Shell,
	func(context.Context) error,
	error,
) {
	return variant.Shell{Screenshots: s}, func(context.Context) error { return nil }, nil
}

func keepShot(
	t *testing.T,
	shot stillShot,
) (
	string,
	error,
) {
	t.Helper()
	rig := newLiveRig(t)
	cfg := rig.config()
	cfg.Launch = shot.launch
	ctx := context.Background()
	session, err := variant.NewLive(cfg).Open(ctx, liveJob(scenario.SurfaceShell, scenario.VariantSteady))
	require.NoError(t, err)
	keepErr := session.Keep()
	require.NoError(t, session.Close(ctx))
	return filepath.Join(rig.artifact, "UF-THR-03-shell-steady-1", "shell.png"), keepErr
}

func TestLiveKeepPreservesTheShellScreenshot(t *testing.T) {
	path, err := keepShot(t, stillShot{png: []byte("png")})
	require.NoError(t, err)
	kept, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "png", string(kept))
}

func TestLiveKeepReportsAFailedShellScreenshot(t *testing.T) {
	failure := errors.New("no window")
	_, err := keepShot(t, stillShot{err: failure})
	require.ErrorIs(t, err, failure)
}
