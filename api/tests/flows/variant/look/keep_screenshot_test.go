package look_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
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
	map[string]string,
	sandbox.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	return desk.Shell{Screenshots: s}, func(context.Context) error { return nil }, nil
}

func keepShot(
	t *testing.T,
	shot stillShot,
) (
	string,
	error,
) {
	t.Helper()
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.Launch = shot.launch
	ctx := context.Background()
	session, err := live.NewLive(cfg).Open(ctx, liverig.LiveJob(kind.SurfaceShell, condition.VariantSteady))
	require.NoError(t, err)
	keepErr := session.Keep()
	require.NoError(t, session.Close(ctx))
	return filepath.Join(rig.Artifact, "UF-THR-03-shell-steady-1", "shell.png"), keepErr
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
