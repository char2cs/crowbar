package ledger_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func portJob(
	ports ...string,
) verdict.Job {
	job := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady)
	job.Scenario.Ports = ports
	return job
}

func TestLiveReservesPortsPerRun(t *testing.T) {
	ctx := context.Background()
	rig := liverig.NewLiveRig(t)
	first := rig.Open(t, portJob("access"))
	second := rig.Open(t, portJob("access"))
	const address = "0.0.0.0:${port.access}"
	one, err := first.Scope.ExpandText(address)
	require.NoError(t, err)
	again, err := first.Scope.ExpandText(address)
	require.NoError(t, err)
	other, err := second.Scope.ExpandText(address)
	require.NoError(t, err)
	require.Equal(t, one, again)
	require.NotEqual(t, one, other)
	require.NoError(t, first.Close(ctx))
	require.NoError(t, second.Close(ctx))
}

func TestLiveWithoutPortsLeavesThemUnresolved(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	session := rig.Open(t, portJob())
	_, err := session.Scope.ExpandText("${port.access}")
	require.ErrorIs(t, err, ledger.ErrUnresolved)
}
