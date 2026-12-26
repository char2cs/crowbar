package endpoint_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/endpoint"
)

func TestServer_Naming(t *testing.T) {
	server := endpoint.ExtensionServer("git")

	assert.Equal(t, "crw", endpoint.CoreServer)
	assert.Equal(t, "crw_git", server)
	id, ok := endpoint.ExtensionOf(server)
	require.True(t, ok)
	assert.Equal(t, "git", id)
}
