package suite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

func args(
	scene.World,
) map[string]any {
	return nil
}

func TestCheckCovered(t *testing.T) {
	routes := []route.Route{{Action: "a.post"}, {Action: "b.delete"}}
	tests := []struct {
		name    string
		cases   map[string]scene.Args
		wantErr []error
	}{
		{name: "every route has a case", cases: map[string]scene.Args{"a.post": args, "b.delete": args}},
		{name: "a new route without a case fails", cases: map[string]scene.Args{"a.post": args}, wantErr: []error{suite.ErrNoCase}},
		{name: "a case for a removed route fails", cases: map[string]scene.Args{"a.post": args, "b.delete": args, "c.patch": args}, wantErr: []error{suite.ErrStaleCase}},
		{name: "both gaps are reported", cases: map[string]scene.Args{"c.patch": args}, wantErr: []error{suite.ErrNoCase, suite.ErrStaleCase}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			double.RequireEveryError(t, suite.CheckCovered(routes, tc.cases), tc.wantErr)
		})
	}
}

func TestEveryShippedMutatingRouteHasACase(t *testing.T) {
	routes, err := route.MutatingRoutes(double.Tables())
	require.NoError(t, err)
	require.NoError(t, suite.CheckCovered(routes, suite.Cases()))
}

func TestCasesAnswerWithTheWorldsIdentifiers(t *testing.T) {
	world := scene.World{SpaceID: "space-1", ThreadID: "thread-1", SpaceDir: "/tmp/space"}
	for action, build := range suite.Cases() {
		t.Run(action, func(t *testing.T) {
			require.NotNil(t, build(world))
		})
	}
	require.Equal(t, "thread-1", suite.Cases()["home.thread.stop"](world)["id"])
	require.Equal(t, "space-1", suite.Cases()["space.update"](world)["projectId"])
}

func TestCasesMintStableDistinctIdentifiers(t *testing.T) {
	world := scene.World{SpaceID: "space-1", ThreadID: "thread-1"}
	first := suite.Cases()["thread.create"](world)["id"]
	require.Equal(t, first, suite.Cases()["thread.create"](world)["id"])
	require.NotEqual(t, first, suite.Cases()["home.thread.create"](world)["id"])
}
