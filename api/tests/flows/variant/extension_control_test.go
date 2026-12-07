package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestExtensionControlRefusals(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.ErrorIs(t, session.Extensions.Toggler.Disable(ctx, "broken"), variant.ErrUnexpected)
	require.ErrorIs(t, session.Extensions.Crasher.Crash(ctx, "broken"), variant.ErrUnexpected)
	require.ErrorIs(t, session.Extensions.Reinstaller.Uninstall(ctx, "broken"), variant.ErrUnexpected)
	require.NoError(t, session.Close(ctx))
}

func TestExtensionControlInstallsFromTheFixturePackage(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.NoError(t, session.Extensions.Reinstaller.Install(ctx, "sample"))
	require.NoError(t, session.Extensions.Reinstaller.Uninstall(ctx, "sample"))
	logs, err := filepath.Glob(filepath.Join(rig.scratch, "*", "home", "ext.log"))
	require.NoError(t, err)
	require.Len(t, logs, 1)
	body, err := os.ReadFile(logs[0])
	require.NoError(t, err)
	installed := filepath.Join(rig.fixtures, "extensions", "sample.crowbar-ext")
	require.Equal(t, "ext install "+installed+"\next uninstall sample\n", string(body))
	require.NoError(t, session.Close(ctx))
}
