package interop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testCheckUsesCase struct {
	name string
	uses []interop.Use
	key  string
}

func TestCheckUses(t *testing.T) {
	const forge = "crowbar:forge/hosting@1.0.0"
	tests := []testCheckUsesCase{
		{"a use", []interop.Use{{Iface: forge}}, ""},
		{"malformed use", []interop.Use{{Iface: "x"}}, "uses[0].iface"},
		{"repeated use", []interop.Use{{Iface: forge}, {Iface: forge}}, "uses"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckUsesCase) run(
	t *testing.T,
) {
	err := interop.Check(nil, tt.uses, check.Listing{})

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, tt.key)
}
