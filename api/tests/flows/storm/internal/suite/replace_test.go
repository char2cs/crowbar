package suite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

func TestCheckReplacingCovered(t *testing.T) {
	routes := []route.Route{{Action: "a.put"}, {Action: "b.put"}}
	tests := []struct {
		name    string
		cases   map[string]suite.Replace
		wantErr []error
	}{
		{name: "every route has a case", cases: map[string]suite.Replace{"a.put": {}, "b.put": {}}},
		{name: "a new put route without a case fails", cases: map[string]suite.Replace{"a.put": {}}, wantErr: []error{suite.ErrNoCase}},
		{name: "a case for a removed route fails", cases: map[string]suite.Replace{"a.put": {}, "b.put": {}, "c.put": {}}, wantErr: []error{suite.ErrStaleCase}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			double.RequireEveryError(t, suite.CheckReplacingCovered(routes, tc.cases), tc.wantErr)
		})
	}
}

func TestEveryShippedReplacingRouteHasACase(t *testing.T) {
	routes, err := route.ReplacingRoutes(double.Tables())
	require.NoError(t, err)
	require.NoError(t, suite.CheckReplacingCovered(routes, suite.ReplaceCases()))
}

func TestReplaceCasesBuildTheirRequests(t *testing.T) {
	world := scene.World{SpaceID: "space-1", ThreadID: "thread-1"}
	for action, put := range suite.ReplaceCases() {
		t.Run(action, func(t *testing.T) {
			requireBuildsRequests(t, world, put)
		})
	}
}

func requireBuildsRequests(
	t *testing.T,
	world scene.World,
	put suite.Replace,
) {
	t.Helper()
	require.NotNil(t, put.Args(world))
	require.NotEmpty(t, put.Read)
	if put.ReadArgs != nil {
		require.NotNil(t, put.ReadArgs(world))
	}
}
