package ask_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func gitManifest(t *testing.T) manifest.Manifest {
	t.Helper()
	raw, err := os.ReadFile("../../../manifest/testdata/git.yaml")
	require.NoError(t, err)
	parsed, err := manifest.Parse(raw)
	require.NoError(t, err)
	return parsed
}

func TestFromListsEveryGrantTheManifestDeclares(t *testing.T) {
	parsed := gitManifest(t)
	parsed.Uses = []manifest.Use{{Iface: "crowbar:forge/hosting@1.0.0"}}

	got := ask.From(parsed, []tool.Source{{Name: "status", Description: "d", Schema: []byte("{}")}})

	assert.Equal(t, []grant.Capability{
		grant.Process("gh"),
		grant.Process("git"),
		grant.Process("glab"),
		grant.Net("avatars.githubusercontent.com"),
		grant.FSReadWrite,
		grant.AgentsStart,
		grant.MCP,
		grant.Use("crowbar:forge/hosting"),
	}, got.Capabilities)
	assert.Equal(t, grant.Template{Program: "git", DenyArgs: parsed.Grants.Process["git"].DenyArgs, AllowConfig: []string{"core.quotePath=false"}, Env: []string{"GIT_OPTIONAL_LOCKS"}}, got.Templates["git"])
	assert.Equal(t, []grant.Tool{{Name: "status", Description: "d", Schema: "{}"}}, got.Tools)
}

func TestFromReadOnlyFilesystemAndSecret(t *testing.T) {
	got := ask.From(manifest.Manifest{Grants: manifest.Grants{FS: manifest.FSRead, Secret: true}}, nil)

	assert.Equal(t, []grant.Capability{grant.FSRead, grant.Secret}, got.Capabilities)
	assert.Nil(t, got.Templates)
}
