package double

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

const FaultDeadline = 5 * time.Minute

func Attempt(
	ctx context.Context,
	rig *rig.Rig,
	action string,
	args map[string]any,
) (
	answer client.Response,
	err error,
) {
	request, err := rig.Resolve(engine.V1, action, args)
	if err != nil {
		return answer, err
	}
	return rig.Do(ctx, request)
}

func Call(
	ctx context.Context,
	t *testing.T,
	rig *rig.Rig,
	action string,
	args map[string]any,
) client.Response {
	t.Helper()
	answer, err := Attempt(ctx, rig, action, args)
	require.NoError(t, err)
	return answer
}

func Seeded(
	ctx context.Context,
	t *testing.T,
	rig *rig.Rig,
) scene.World {
	t.Helper()
	world, err := suite.Seed(ctx, EnvOver(t, rig))
	require.NoError(t, err)
	return world
}
