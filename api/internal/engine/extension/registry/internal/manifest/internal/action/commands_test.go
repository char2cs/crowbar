package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

func TestCheckCommands(t *testing.T) {
	tests := []struct {
		name   string
		change func(*document.Manifest)
		key    string
	}{
		{"valid", func(*document.Manifest) {}, ""},
		{"bad id", func(m *document.Manifest) { m.Contributes.Commands[0].ID = "a b" }, "commands[0].id"},
		{"missing title", func(m *document.Manifest) { m.Contributes.Commands[0].Title = "" }, "commands[0].title"},
		{"bad when", func(m *document.Manifest) { m.Contributes.Commands[0].When = "x" }, "commands[0].when"},
		{"opens a modal", func(m *document.Manifest) { m.Contributes.Commands[0].Opens = &document.Opens{Modal: "discard"} }, "opens.modal"},
		{"opens an undeclared tab", func(m *document.Manifest) { m.Contributes.Commands[0].Opens = &document.Opens{IDETab: "x"} }, "opens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := valid(t)
			tt.change(&parsed)

			err := action.CheckCommands(parsed)

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			requireRejected(t, err, tt.key)
		})
	}
}
