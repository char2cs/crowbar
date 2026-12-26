package double

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

const FaultDeadline = 5 * time.Minute

func Attempt(
	ctx context.Context,
	rig *storm.Rig,
	action string,
	args map[string]any,
) (
	answer client.Response,
	err error,
) {
	request, err := rig.Resolve(daemon.V1, action, args)
	if err != nil {
		return answer, err
	}
	return rig.Do(ctx, request)
}

func Call(
	ctx context.Context,
	tb testing.TB,
	rig *storm.Rig,
	action string,
	args map[string]any,
) client.Response {
	tb.Helper()
	answer, err := Attempt(ctx, rig, action, args)
	if err != nil {
		tb.Fatalf("call %s: %v", action, err)
	}
	return answer
}

func Seeded(
	ctx context.Context,
	tb testing.TB,
	rig *storm.Rig,
) scene.World {
	tb.Helper()
	world, err := suite.Seed(ctx, EnvOver(tb, rig))
	if err != nil {
		tb.Fatalf("seed: %v", err)
	}
	return world
}
