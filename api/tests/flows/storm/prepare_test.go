package storm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

var errPrepare = errors.New("prepare refused")

func TestStormPutPreparesTheWorldBeforeBuildingTheRequest(t *testing.T) {
	stub := &putEngine{}
	env := storm.Env{Caller: stub, Resolver: stub, NewDir: func() (string, error) { return "/tmp/dir", nil }}
	var built storm.World
	put := storm.Replace{
		Prepare: func(_ context.Context, _ storm.Env, world storm.World) (storm.World, error) {
			world.FolderID = "prepared"
			return world, nil
		},
		Args: func(world storm.World) map[string]any {
			built = world
			return nil
		},
		Read: "probe.get",
	}

	require.NoError(t, storm.StormPut(context.Background(), env, storm.Route{Action: "probe"}, put))

	require.Equal(t, "prepared", built.FolderID)
}

func TestStormPutStopsWhenThePreparationFails(t *testing.T) {
	stub := &putEngine{}
	env := storm.Env{Caller: stub, Resolver: stub, NewDir: func() (string, error) { return "/tmp/dir", nil }}
	put := storm.Replace{
		Prepare: func(context.Context, storm.Env, storm.World) (storm.World, error) { return storm.World{}, errPrepare },
		Args:    func(storm.World) map[string]any { return nil },
	}

	err := storm.StormPut(context.Background(), env, storm.Route{Action: "probe"}, put)

	require.ErrorIs(t, err, errPrepare)
}
