package set_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func TestFromListsEveryGrantTheManifestDeclares(t *testing.T) {
	parsed := gitManifest(t)
	parsed.Uses = []manifest.Use{{Iface: "crowbar:forge/hosting@1.0.0"}}

	got := set.Ask(parsed, []tool.Source{{Name: "status", Description: "d", Schema: []byte("{}")}})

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
	got := set.Ask(manifest.Manifest{Grants: manifest.Grants{FS: manifest.FSRead, Secret: true}}, nil)

	assert.Equal(t, []grant.Capability{grant.FSRead, grant.Secret}, got.Capabilities)
	assert.Nil(t, got.Templates)
}

func TestAskNamesEveryWideGrant(t *testing.T) {
	tests := []struct {
		name     string
		declared manifest.Grants
		want     grant.Capability
	}{
		{name: "any program", declared: manifest.Grants{ProcessAny: true}, want: grant.ProcessAny},
		{name: "any address", declared: manifest.Grants{NetAny: true}, want: grant.NetAny},
		{name: "agents in the background", declared: manifest.Grants{Agents: manifest.AgentsBackground}, want: grant.AgentsBackground},
		{name: "reading threads", declared: manifest.Grants{Threads: manifest.ThreadsRead}, want: grant.ThreadsRead},
		{name: "web return", declared: manifest.Grants{WebReturn: true}, want: grant.WebReturn},
		{name: "any use", declared: manifest.Grants{Use: manifest.UseAny}, want: grant.UseAny},
		{name: "instructions", declared: manifest.Grants{Instructions: true}, want: grant.Instructions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := set.Ask(manifest.Manifest{Grants: tt.declared}, nil)

			assert.Equal(t, []grant.Capability{tt.want}, got.Capabilities)
		})
	}
}
