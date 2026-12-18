package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestLiveRegistersEveryGivenSpaceAndCapturesItsID(t *testing.T) {
	rig := newLiveRig(t)
	require.NoError(t, os.MkdirAll(filepath.Join(rig.fixtures, "spaces", "second"), 0o700))
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady,
		scenario.Fixture{Space: "main"},
		scenario.Fixture{Space: "second"},
		scenario.Fixture{Repo: &scenario.RepoFixture{Name: "lib", Commits: 1}},
	))

	workdir := filepath.Dir(filepath.Dir(session.Root))
	require.Equal(t, []string{
		"space:main=" + filepath.Join(workdir, "spaces", "main"),
		"space:second=" + filepath.Join(workdir, "spaces", "second"),
	}, spaceRoutes(rig.seen()))
	tests := []struct {
		reference string
		want      string
	}{
		{reference: "${space.main.id}", want: "id-main"},
		{reference: "${space.second.id}", want: "id-second"},
		{reference: "${space.main.path}", want: filepath.Join(workdir, "spaces", "main")},
		{reference: "${repo.lib.path}", want: filepath.Join(workdir, "repos", "lib", "repo")},
		{reference: "${workdir}", want: workdir},
	}
	for _, tc := range tests {
		got, err := session.Scope.ExpandText(tc.reference)
		require.NoError(t, err, tc.reference)
		require.Equal(t, tc.want, got, tc.reference)
	}
	require.Equal(t, filepath.Join(workdir, "spaces", "main"), session.Root)
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveReadsTheSpaceIDFromTheDevelopOperationEnvelope(t *testing.T) {
	rig := newLiveRig(t)
	rig.envelope = true
	config := rig.config()
	config.Version = daemon.V0
	config.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: tables()[daemon.V1]})
	session, err := variant.NewLive(config).Open(context.Background(), liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Space: "main"}))
	require.NoError(t, err)
	got, err := session.Scope.ExpandText("${space.main.id}")
	require.NoError(t, err)
	require.Equal(t, "id-main", got)
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveRegistrationFailureCleansUp(t *testing.T) {
	rig := newLiveRig(t)
	cfg := rig.config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V1: {
		variant.ActionPairRedeem: {Method: "POST", Path: "/pair"},
		variant.ActionStreamOpen: {Method: "GET", Path: "/stream"},
	}})
	_, err := variant.NewLive(cfg).Open(context.Background(), liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Space: "main"}))
	require.ErrorContains(t, err, `register space "main"`)
	require.Empty(t, rig.leftovers())
	require.True(t, rig.engines[0].stopped)
}

func spaceRoutes(
	seen []string,
) (
	spaces []string,
) {
	for _, route := range seen {
		if strings.HasPrefix(route, "space:") {
			spaces = append(spaces, route)
		}
	}
	return spaces
}
