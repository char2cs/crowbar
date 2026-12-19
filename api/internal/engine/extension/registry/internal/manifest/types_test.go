package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestInterfaceFile(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		want      string
	}{
		{"a versioned reference", "crowbar:forge/hosting@1.0.0", "interfaces/hosting.json"},
		{"another interface", "crowbar:vcs/branches@2.1.0", "interfaces/branches.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, manifest.InterfaceFile(tt.reference))
		})
	}
}
