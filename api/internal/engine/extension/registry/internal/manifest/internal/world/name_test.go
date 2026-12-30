package world_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func TestDeclared(t *testing.T) {
	tests := []struct {
		name  string
		world string
		ok    bool
	}{
		{"the extension world", "crowbar:extension/extension@1.0.0", true},
		{"another world", "crowbar:other/other@1.0.0", false},
		{"no version", "crowbar:extension/extension", false},
		{"malformed version", "crowbar:extension/extension@x", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := world.Declared(tt.world)

			assert.Equal(t, tt.ok, ok)
		})
	}
}

func TestSupportedIsTheOneContract(t *testing.T) {
	declared, ok := world.Declared("crowbar:extension/extension@1.1.0")

	assert.True(t, ok)
	assert.Zero(t, world.Compare(declared, world.Supported()))
}
