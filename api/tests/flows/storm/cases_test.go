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
			requireEveryError(t, storm.CheckCovered(routes, tc.cases), tc.wantErr)
		})
	}
}

func requireEveryError(
	t *testing.T,
	err error,
	wants []error,
) {
	t.Helper()
	if len(wants) == 0 {
		require.NoError(t, err)
		return
	}
	for _, want := range wants {
		require.ErrorIs(t, err, want)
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
