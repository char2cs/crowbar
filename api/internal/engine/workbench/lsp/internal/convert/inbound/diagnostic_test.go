package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func TestDiagnosticFromLSPMapsEveryField(t *testing.T) {
	cases := []struct {
		name string
		raw  wire.Diagnostic
		want lsp.Diagnostic
	}{
		{
			name: "full diagnostic",
			raw: wire.Diagnostic{
				Range: wire.Range{
					Start: wire.Position{Line: 2, Character: 4},
					End:   wire.Position{Line: 2, Character: 10},
				},
				Severity: 1,
				Message:  "undefined: foo",
				Source:   "gopls",
				Code:     "E001",
			},
			want: lsp.Diagnostic{
				FilePath: "/project/main.go",
				Range: span.Range{
					Start: span.Position{Line: 2, Character: 4},
					End:   span.Position{Line: 2, Character: 10},
				},
				Severity: "error",
				Message:  "undefined: foo",
				Source:   "gopls",
				Code:     "E001",
			},
		},
		{
			name: "optional fields stay empty",
			raw:  wire.Diagnostic{Severity: 2, Message: "warning message"},
			want: lsp.Diagnostic{FilePath: "/project/main.go", Severity: "warning", Message: "warning message"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := inbound.DiagnosticFromLSP("file:///project/main.go", tc.raw)
			assert.Equal(t, tc.want, got)
		})
	}
}
