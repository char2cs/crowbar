package refuse_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
)

func TestExtensionControlRefusals(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.ErrorIs(t, session.Extensions.Toggler.Disable(ctx, "broken"), ledger.ErrUnexpected)
	require.ErrorIs(t, session.Extensions.Crasher.Crash(ctx, "broken"), ledger.ErrUnexpected)
	require.ErrorIs(t, session.Extensions.Reinstaller.Uninstall(ctx, "broken"), ledger.ErrUnexpected)
	require.NoError(t, session.Close(ctx))
}

func TestExtensionControlInstallsFromTheFixturePackage(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.NoError(t, session.Extensions.Reinstaller.Install(ctx, "workflow"))
	require.NoError(t, session.Extensions.Reinstaller.Uninstall(ctx, "workflow"))
	logs, err := filepath.Glob(filepath.Join(rig.Scratch, "*", "home", "ext.log"))
	require.NoError(t, err)
	require.Len(t, logs, 1)
	body, err := os.ReadFile(logs[0])
	require.NoError(t, err)
	installed := filepath.Join(rig.Testdata, "extensions", "sample.crowbar-ext")
	require.Equal(t, "ext install "+installed+"\next uninstall workflow\n", string(body))
	require.NoError(t, session.Close(ctx))
}

func TestOpeningASampleScenarioInstallsAndEnablesTheSamplePackages(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Extension: "sample"}))
	logs, err := filepath.Glob(filepath.Join(rig.Scratch, "*", "home", "ext.log"))
	require.NoError(t, err)
	require.Len(t, logs, 1)
	body, err := os.ReadFile(logs[0])
	require.NoError(t, err)
	packages := filepath.Join(rig.Testdata, "extensions")
	require.Equal(t, "ext install "+filepath.Join(packages, "sample.crowbar-ext")+
		"\next install "+filepath.Join(packages, "forge.crowbar-ext")+
		"\next install "+filepath.Join(packages, "consumer.crowbar-ext")+"\n", string(body))
	require.Equal(t, []string{"approve:workflow:mcp", "enable:workflow", "approve:forge:mcp", "enable:forge", "enable:consumer"}, rig.ExtensionRoutes())
	require.NoError(t, session.Close(context.Background()))
}

func TestExtensionControlEnableDoesNotApprove(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, session.Extensions.Toggler.Enable(ctx, "workflow"))
	require.Equal(t, []string{"enable:workflow"}, rig.ExtensionRoutes())
	require.NoError(t, session.Extensions.Approver.Approve(ctx, "workflow"))
	require.Equal(t, []string{"enable:workflow", "approve:workflow:mcp"}, rig.ExtensionRoutes())
	require.NoError(t, session.Close(ctx))
}
