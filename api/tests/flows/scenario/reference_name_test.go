package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestReferenceNames(t *testing.T) {
	require.Equal(t, "space.main.path", scenario.SpacePath("main"))
	require.Equal(t, "space.main.id", scenario.SpaceID("main"))
	require.Equal(t, "repo.lib.path", scenario.RepoPath("lib"))
	require.Equal(t, "host.h.url", scenario.HostURL("h"))
	require.Equal(t, "host.h.code", scenario.HostCode("h"))
	require.Equal(t, "workdir", scenario.Workdir())
}
