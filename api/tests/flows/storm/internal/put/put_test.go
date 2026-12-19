package put_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/put"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

func TestPut(t *testing.T) {
	replace := suite.Replace{Args: double.NoArgs, Read: "probe.get"}
	tests := []struct {
		name    string
		engine  *double.PutEngine
		wantErr []error
	}{
		{name: "a replacing write applied twice changes nothing", engine: &double.PutEngine{}},
		{name: "a second write that changes state is caught", engine: &double.PutEngine{Growing: true}, wantErr: []error{link.ErrEffect}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := link.Env{Caller: tc.engine, Resolver: tc.engine, NewDir: double.FixedDir}

			err := put.Check(context.Background(), env, route.Route{Action: "probe"}, replace)

			double.RequireEveryError(t, err, tc.wantErr)
		})
	}
}

func TestEveryReplacingRouteTwiceHasTheSameState(t *testing.T) {
	routes, err := route.ReplacingRoutes(double.Tables())
	require.NoError(t, err)
	cases := suite.ReplaceCases()
	require.NoError(t, suite.CheckReplacingCovered(routes, cases))
	rig := double.StartRig(t, rig.Config{})
	env := double.EnvOver(t, rig)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	for _, route := range routes {
		t.Run(route.Action, func(t *testing.T) {
			require.NoError(t, put.Check(ctx, env, route, cases[route.Action]))
		})
	}
}
