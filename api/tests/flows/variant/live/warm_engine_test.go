package live_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"

	"github.com/stretchr/testify/require"
)

func TestLiveSaysWhenTheWarmEngineCannotStart(t *testing.T) {
	runner := live.NewLive(live.Config{
		Binary:    daemon.Binary{Path: testkit.PathsBinary(t)},
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   t.TempDir(),
		WarmCache: true,
	})

	_, err := runner.Open(t.Context(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))

	require.ErrorContains(t, err, "warm engine")
}
