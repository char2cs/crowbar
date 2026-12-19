package lsp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestNew_BuildsAnEngine(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]registry.ServerSpec
	}{
		{"defaults", nil},
		{"overrides", map[string]registry.ServerSpec{
			".go": {Command: "gopls-x", LanguageID: "go", Extensions: []string{".go"}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, New(&fixture.Emitter{}, tt.overrides))
		})
	}
}

func TestSpawnProcess_BadCommandErrors(t *testing.T) {
	_, err := spawnProcess(
		context.Background(),
		registry.ServerSpec{Command: "crowbar-no-such-lsp-binary-xyz"},
		t.TempDir(),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: spawn")
}
