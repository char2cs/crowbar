package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
)

func TestServer_Naming(t *testing.T) {
	lister := toolset.New(fakeRegistry{extensions: []toolset.Extension{served("git")}}, fakeSwitch{on: true})

	names, err := lister.Names(t.Context(), "runner-1", "claude")

	require.NoError(t, err)
	assert.Equal(t, []string{toolset.CoreServer, "crw_git"}, names)
	tools, err := lister.Tools(t.Context(), "claude", names[1])
	require.NoError(t, err)
	assert.Equal(t, []string{"tool_git"}, toolNames(tools))
}
