package identity_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
)

func listing(
	parsed document.Manifest,
) check.Listing {
	return check.Listing{UI: parsed.UI, Files: parsed.Files}
}

type testCheckWorldCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckWorld(t *testing.T) {
	tests := []testCheckWorldCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"malformed world", func(m *document.Manifest) { m.World = "x" }, "world"},
		{"older world", func(m *document.Manifest) { m.World = "crowbar:extension/extension@0.1.0" }, "world"},
		{"ui without a trailing slash", func(m *document.Manifest) { m.UI = "ui" }, "ui"},
		{"ui outside the package", func(m *document.Manifest) { m.UI = "../ui/" }, "ui"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckWorldCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := identity.CheckWorld(parsed.World, parsed.Wasm, listing(parsed))

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
