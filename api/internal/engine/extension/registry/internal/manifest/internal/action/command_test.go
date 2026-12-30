package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

type testCheckCommandsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckCommands(t *testing.T) {
	tests := []testCheckCommandsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"bad id", func(m *document.Manifest) { m.Contributes.Commands[0].ID = "a b" }, "commands[0].id"},
		{"missing title", func(m *document.Manifest) { m.Contributes.Commands[0].Title = "" }, "commands[0].title"},
		{"bad when", func(m *document.Manifest) { m.Contributes.Commands[0].When = visibility.List{"x"} }, "commands[0].when"},
		{"opens a modal", func(m *document.Manifest) { m.Contributes.Commands[0].Opens = &open.Targets{Modal: "discard"} }, "opens.modal"},
		{"opens an undeclared tab", func(m *document.Manifest) { m.Contributes.Commands[0].Opens = &open.Targets{IDETab: "x"} }, "opens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCommandsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := action.CheckCommands(listing(parsed), parsed.Contributes.Commands, pages(parsed))

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
