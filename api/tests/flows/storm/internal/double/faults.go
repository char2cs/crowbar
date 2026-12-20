package double

import (
	"context"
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
	t Reporter,
	rig *storm.Rig,
	action string,
	args map[string]any,
) client.Response {
	t.Helper()
	answer, err := Attempt(ctx, rig, action, args)
	if err != nil {
		t.Fatalf("call %s: %v", action, err)
	}
	return answer
}

func Seeded(
	ctx context.Context,
	t Reporter,
	rig *storm.Rig,
) scene.World {
	t.Helper()
	world, err := suite.Seed(ctx, EnvOver(t, rig))
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return world
}
