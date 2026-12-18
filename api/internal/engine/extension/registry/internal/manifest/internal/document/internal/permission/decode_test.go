package permission_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestNestedGrantValuesAreDecodedStrictly(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		key  string
	}{
		{"unknown process field", "[{process: {git: {program: git, bogus: 1}}}]", "grants.process"},
		{"net is not a list", "[{net: {a: b}}]", "grants.net"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got permission.Grants

			err := yaml.Unmarshal([]byte(tt.yaml), &got)

			var bad refuse.BadPackage
			require.ErrorAs(t, err, &bad)
			assert.Contains(t, bad.Key, tt.key)
		})
	}
}
