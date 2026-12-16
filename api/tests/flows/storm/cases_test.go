package storm_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

func args(
	storm.World,
) map[string]any {
	return nil
}

func TestCheckCovered(t *testing.T) {
	routes := []storm.Route{{Action: "a.post"}, {Action: "b.delete"}}
	tests := []struct {
		name    string
		cases   map[string]storm.Args
		wantErr []error
	}{
		{name: "every route has a case", cases: map[string]storm.Args{"a.post": args, "b.delete": args}},
		{name: "a new route without a case fails", cases: map[string]storm.Args{"a.post": args}, wantErr: []error{storm.ErrNoCase}},
		{name: "a case for a removed route fails", cases: map[string]storm.Args{"a.post": args, "b.delete": args, "c.patch": args}, wantErr: []error{storm.ErrStaleCase}},
		{name: "both gaps are reported", cases: map[string]storm.Args{"c.patch": args}, wantErr: []error{storm.ErrNoCase, storm.ErrStaleCase}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := storm.CheckCovered(routes, tc.cases)
			if len(tc.wantErr) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tc.wantErr {
				require.ErrorIs(t, err, want)
			}
		})
	}
}

func TestEveryShippedMutatingRouteHasACase(t *testing.T) {
	routes, err := storm.MutatingRoutes(os.DirFS("../binding"))
	require.NoError(t, err)
	require.NoError(t, storm.CheckCovered(routes, storm.Cases()))
}

func TestCasesAnswerWithTheWorldsIdentifiers(t *testing.T) {
	world := storm.World{SpaceID: "space-1", ThreadID: "thread-1", SpaceDir: "/tmp/space"}
	for action, build := range storm.Cases() {
		t.Run(action, func(t *testing.T) {
			require.NotNil(t, build(world))
		})
	}
	require.Equal(t, "thread-1", storm.Cases()["home.thread.stop"](world)["id"])
	require.Equal(t, "space-1", storm.Cases()["space.update"](world)["projectId"])
}

func TestCasesMintStableDistinctIdentifiers(t *testing.T) {
	world := storm.World{SpaceID: "space-1", ThreadID: "thread-1"}
	first := storm.Cases()["thread.create"](world)["id"]
	require.Equal(t, first, storm.Cases()["thread.create"](world)["id"])
	require.NotEqual(t, first, storm.Cases()["home.thread.create"](world)["id"])
}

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
			err := storm.CheckReplacingCovered(routes, tc.cases)
			if len(tc.wantErr) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tc.wantErr {
				require.ErrorIs(t, err, want)
			}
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
			require.NotNil(t, put.Args(world))
			require.NotEmpty(t, put.Read)
			if put.ReadArgs != nil {
				require.NotNil(t, put.ReadArgs(world))
			}
		})
	}
}
