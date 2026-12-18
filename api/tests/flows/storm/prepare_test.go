package storm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

var errPrepare = errors.New("prepare refused")

func envOverPut(
	stub *putEngine,
) storm.Env {
	return storm.Env{Caller: stub, Resolver: stub, NewDir: fixedDir}
}

func noArgs(
	storm.World,
) map[string]any {
	return nil
}

func TestPutPreparesTheWorldBeforeBuildingTheRequest(t *testing.T) {
	stub := &putEngine{}
	var built storm.World
	put := storm.Replace{
		Prepare: func(
			_ context.Context,
			_ storm.Env,
			world storm.World,
		) (
			storm.World,
			error,
		) {
			world.FolderID = "prepared"
			return world, nil
		},
		Args: func(
			world storm.World,
		) map[string]any {
			built = world
			return nil
		},
		Read: "probe.get",
	}

	require.NoError(t, storm.Put(context.Background(), envOverPut(stub), storm.Route{Action: "probe"}, put))

	require.Equal(t, "prepared", built.FolderID)
}

func TestPutStopsWhenThePreparationFails(t *testing.T) {
	stub := &putEngine{}
	put := storm.Replace{
		Prepare: func(
			context.Context,
			storm.Env,
			storm.World,
		) (
			storm.World,
			error,
		) {
			return storm.World{}, errPrepare
		},
		Args: noArgs,
	}

	err := storm.Put(context.Background(), envOverPut(stub), storm.Route{Action: "probe"}, put)

	require.ErrorIs(t, err, errPrepare)
}
