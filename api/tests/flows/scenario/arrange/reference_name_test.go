package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
)

func TestReferenceNames(t *testing.T) {
	require.Equal(t, "space.main.path", arrange.SpacePath("main"))
	require.Equal(t, "space.main.id", arrange.SpaceID("main"))
	require.Equal(t, "repo.lib.path", arrange.RepoPath("lib"))
	require.Equal(t, "host.h.url", arrange.HostURL("h"))
	require.Equal(t, "host.h.code", arrange.HostCode("h"))
	require.Equal(t, "workdir", arrange.Workdir())
}
