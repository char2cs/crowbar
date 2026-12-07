package manager

import (
	"testing"

	"github.com/stretchr/testify/assert"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestWithLookPath_DecidesWhetherTheBinaryIsInstalled(
	t *testing.T,
) {
	tests := []struct {
		name string
		opts []Option
		want domlsp.ServerState
	}{
		{"found", []Option{installedLookPath()}, domlsp.ServerStopped},
		{"missing", []Option{WithLookPath(missingLookPath)}, domlsp.ServerNotInstalled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{}
			m := New(registry.New(nil), h.spawn, tt.opts...)

			assert.Equal(t, tt.want, m.Status("a", "main.go").State)
		})
	}
}
