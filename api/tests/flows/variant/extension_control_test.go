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
	require.NoError(t, session.Extensions.Reinstaller.Install(ctx, "workflow"))
	require.NoError(t, session.Extensions.Reinstaller.Uninstall(ctx, "workflow"))
	logs, err := filepath.Glob(filepath.Join(rig.scratch, "*", "home", "ext.log"))
	require.NoError(t, err)
	require.Len(t, logs, 1)
	body, err := os.ReadFile(logs[0])
	require.NoError(t, err)
	installed := filepath.Join(rig.testdata, "extensions", "sample.crowbar-ext")
	require.Equal(t, "ext install "+installed+"\next uninstall workflow\n", string(body))
	require.NoError(t, session.Close(ctx))
}

func TestOpeningASampleScenarioInstallsAndEnablesTheSamplePackages(t *testing.T) {
	rig := newLiveRig(t)
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Extension: "sample"}))
	logs, err := filepath.Glob(filepath.Join(rig.scratch, "*", "home", "ext.log"))
	require.NoError(t, err)
	require.Len(t, logs, 1)
	body, err := os.ReadFile(logs[0])
	require.NoError(t, err)
	packages := filepath.Join(rig.testdata, "extensions")
	require.Equal(t, "ext install "+filepath.Join(packages, "sample.crowbar-ext")+
		"\next install "+filepath.Join(packages, "forge.crowbar-ext")+
		"\next install "+filepath.Join(packages, "consumer.crowbar-ext")+"\n", string(body))
	require.Equal(t, []string{"approve:workflow:mcp", "enable:workflow", "approve:forge:mcp", "enable:forge", "enable:consumer"}, rig.extensionRoutes())
	require.NoError(t, session.Close(context.Background()))
}

func TestExtensionControlEnableDoesNotApprove(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, session.Extensions.Toggler.Enable(ctx, "workflow"))
	require.Equal(t, []string{"enable:workflow"}, rig.extensionRoutes())
	require.NoError(t, session.Extensions.Approver.Approve(ctx, "workflow"))
	require.Equal(t, []string{"enable:workflow", "approve:workflow:mcp"}, rig.extensionRoutes())
	require.NoError(t, session.Close(ctx))
}
