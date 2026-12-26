package boot_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
)

type silentEngine struct{}

func (silentEngine) PID() int {
	return 1
}

func (silentEngine) WaitHealthy(
	context.Context,
) error {
	return nil
}

func (silentEngine) Stop(
	context.Context,
) error {
	return nil
}

func TestOpenNeedsTheEngineToReportItsAddress(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.Start = func(
		context.Context,
		engine.Spec,
	) (
		domainboot.Engine,
		error,
	) {
		return silentEngine{}, nil
	}
	_, err := live.NewLive(cfg).Open(context.Background(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.ErrorIs(t, err, boot.ErrNoAddress)
	require.Empty(t, rig.Leftovers())
}
