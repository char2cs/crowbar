package double_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestCallAndAttemptReachTheEngine(t *testing.T) {
	started := double.StartRig(t, double.RigConfig(t, ""))
	ctx := context.Background()
	require.Equal(t, http.StatusOK, double.Call(ctx, t, started, "space.list", nil).Status)
	answer, err := double.Attempt(ctx, started, "space.list", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.Status)
}

func TestSeededCreatesTheWorldTheStormUses(t *testing.T) {
	started := double.StartRig(t, double.RigConfig(t, "claude-ask.yaml"))
	world := double.Seeded(context.Background(), t, started)
	require.NotEmpty(t, world.SpaceID)
}
