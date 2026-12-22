package interop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testCheckCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheck(t *testing.T) {
	const forge = "crowbar:forge/hosting@1.0.0"
	tests := []testCheckCase{
		{"nothing", func(*document.Manifest) {}, ""},
		{"provides and uses", func(m *document.Manifest) {
			m.Provides = []string{forge}
			m.Files = map[string]string{"interfaces/hosting.json": ""}
			m.Uses = []interop.Use{{Iface: forge}}
		}, ""},
		{"malformed provides", func(m *document.Manifest) { m.Provides = []string{"forge"} }, "provides"},
		{"provides without a version", func(m *document.Manifest) { m.Provides = []string{"crowbar:forge/hosting"} }, "provides"},
		{"malformed use", func(m *document.Manifest) { m.Uses = []interop.Use{{Iface: "x"}} }, "uses[0].iface"},
		{"repeated use", func(m *document.Manifest) { m.Uses = []interop.Use{{Iface: forge}, {Iface: forge}} }, "uses"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	var parsed document.Manifest
	tt.change(&parsed)

	err := interop.Check(parsed.Provides, parsed.Uses, check.Listing{Files: parsed.Files})

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, tt.key)
}

func TestInterfaceFile(t *testing.T) {
	assert.Equal(t, "interfaces/hosting.json", interop.InterfaceFile("crowbar:forge/hosting@1.0.0"))
}
