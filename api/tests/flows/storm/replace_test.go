package storm_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

func TestCheckReplacingCovered(t *testing.T) {
	routes := []storm.Route{{Action: "a.put"}, {Action: "b.put"}}
	tests := []struct {
		name    string
		cases   map[string]storm.Replace
		wantErr []error
	}{
		{name: "every route has a case", cases: map[string]storm.Replace{"a.put": {}, "b.put": {}}},
		{name: "a new put route without a case fails", cases: map[string]storm.Replace{"a.put": {}}, wantErr: []error{storm.ErrNoCase}},
		{name: "a case for a removed route fails", cases: map[string]storm.Replace{"a.put": {}, "b.put": {}, "c.put": {}}, wantErr: []error{storm.ErrStaleCase}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireEveryError(t, storm.CheckReplacingCovered(routes, tc.cases), tc.wantErr)
		})
	}
}

func TestEveryShippedReplacingRouteHasACase(t *testing.T) {
	routes, err := storm.ReplacingRoutes(os.DirFS("../binding"))
	require.NoError(t, err)
	require.NoError(t, storm.CheckReplacingCovered(routes, storm.ReplaceCases()))
}

func TestReplaceCasesBuildTheirRequests(t *testing.T) {
	world := storm.World{SpaceID: "space-1", ThreadID: "thread-1"}
	for action, put := range storm.ReplaceCases() {
		t.Run(action, func(t *testing.T) {
			requireBuildsRequests(t, world, put)
		})
	}
}

func requireBuildsRequests(
	t *testing.T,
	world storm.World,
	put storm.Replace,
) {
	t.Helper()
	require.NotNil(t, put.Args(world))
	require.NotEmpty(t, put.Read)
	if put.ReadArgs != nil {
		require.NotNil(t, put.ReadArgs(world))
	}
}
