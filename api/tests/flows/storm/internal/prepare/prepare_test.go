package prepare_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/put"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

var errPrepare = errors.New("prepare refused")

func envOverPut(
	stub *double.PutEngine,
) link.Env {
	return link.Env{Caller: stub, Resolver: stub, NewDir: double.FixedDir}
}

func TestPutPreparesTheWorldBeforeBuildingTheRequest(t *testing.T) {
	stub := &double.PutEngine{}
	var built scene.World
	replace := suite.Replace{
		Prepare: func(
			_ context.Context,
			_ link.Env,
			world scene.World,
		) (
			scene.World,
			error,
		) {
			world.FolderID = "prepared"
			return world, nil
		},
		Args: func(
			world scene.World,
		) map[string]any {
			built = world
			return nil
		},
		Read: "probe.get",
	}

	require.NoError(t, put.Check(context.Background(), envOverPut(stub), route.Route{Action: "probe"}, replace))

	require.Equal(t, "prepared", built.FolderID)
}

func TestPutStopsWhenThePreparationFails(t *testing.T) {
	stub := &double.PutEngine{}
	replace := suite.Replace{
		Prepare: func(
			context.Context,
			link.Env,
			scene.World,
		) (
			scene.World,
			error,
		) {
			return scene.World{}, errPrepare
		},
		Args: double.NoArgs,
	}

	err := put.Check(context.Background(), envOverPut(stub), route.Route{Action: "probe"}, replace)

	require.ErrorIs(t, err, errPrepare)
}
