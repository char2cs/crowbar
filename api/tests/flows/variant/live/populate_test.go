package live_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func TestLiveRegistersEveryGivenSpaceAndCapturesItsID(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	require.NoError(t, os.MkdirAll(filepath.Join(rig.Fixtures, "spaces", "second"), 0o700))
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady,
		arrange.Fixture{Space: "main"},
		arrange.Fixture{Space: "second"},
		arrange.Fixture{Repo: &arrange.RepoFixture{Name: "lib", Commits: 1}},
	))

	workdir := filepath.Dir(filepath.Dir(session.Root))
	require.Equal(t, []string{
		"space:main=" + filepath.Join(workdir, "spaces", "main"),
		"space:second=" + filepath.Join(workdir, "spaces", "second"),
	}, spaceRoutes(rig.Seen()))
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
	rig := liverig.NewLiveRig(t)
	rig.Envelope = true
	config := rig.Config()
	config.Version = daemon.V0
	config.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: liverig.Tables()[daemon.V1]})
	session, err := live.NewLive(config).Open(context.Background(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Space: "main"}))
	require.NoError(t, err)
	got, err := session.Scope.ExpandText("${space.main.id}")
	require.NoError(t, err)
	require.Equal(t, "id-main", got)
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveRegistrationFailureCleansUp(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V1: {
		refuse.ActionPairRedeem: {Method: "POST", Path: "/pair"},
		refuse.ActionStreamOpen: {Method: "GET", Path: "/stream"},
	}})
	_, err := live.NewLive(cfg).Open(context.Background(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Space: "main"}))
	require.ErrorContains(t, err, `register space "main"`)
	require.Empty(t, rig.Leftovers())
	require.True(t, rig.Engines[0].Stopped)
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
