package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

const hostingDocument = `{
  "functions": [{"name": "pull-request-for", "input": {"type": "object"}, "result": {"type": "string"}}],
  "events": [{"name": "forge.pr-changed", "schema": {"type": "object"}}]
}`

func interopEdits() []edit {
	return []edit{
		{old: "files:\n", replacement: "files:\n  interfaces/hosting.json: 1d4f04c229539c7c0e8174fc7b0a1b90d2e58b620ea351c08780cb1eeca402da\n"},
		{old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0]"},
		{old: "uses: []", replacement: "uses: [{ iface: crowbar:review/threads@2.1.0 }]"},
	}
}

func TestInterop(t *testing.T) {
	reader := contribution.NewReader(pack{
		manifest: manifestWith(t, interopEdits()...),
		files:    map[string][]byte{"interfaces/hosting.json": []byte(hostingDocument)},
	})

	got, ask, _, err := reader.Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, []contribution.Interface{{
		Ref:       "crowbar:forge/hosting@1.0.0",
		Functions: []contribution.Function{{Name: "pull-request-for", Input: []byte(`{"type": "object"}`), Result: []byte(`{"type": "string"}`)}},
		Events:    []contribution.Event{{Name: "forge.pr-changed", Schema: []byte(`{"type": "object"}`)}},
	}}, got.Provides)
	assert.Equal(t, []string{"crowbar:review/threads@2.1.0"}, got.Uses)
	assert.Contains(t, ask.Capabilities, grant.Use("crowbar:review/threads"))
}

func TestInterop_Refuses(t *testing.T) {
	tests := []struct {
		name string
		pack pack
		ref  string
	}{
		{name: "interface file missing", pack: pack{manifest: manifestWith(t, interopEdits()...), missing: "interfaces/hosting.json"}, ref: "crowbar:forge/hosting@1.0.0"},
		{name: "interface file malformed", pack: pack{manifest: manifestWith(t, interopEdits()...), files: map[string][]byte{"interfaces/hosting.json": []byte("{not json")}}, ref: "crowbar:forge/hosting@1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := contribution.NewReader(tt.pack).Read(bundle.Unpacked{ID: gitID})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.ref)
		})
	}
}
