package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

type testCheckDeclaredCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckDeclared(t *testing.T) {
	tests := []testCheckDeclaredCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"unknown decoration", func(m *document.Manifest) { m.Contributes.Decorations = []string{"row.x"} }, "decorations"},
		{"unknown slot", func(m *document.Manifest) { m.Contributes.Slots = []string{"x"} }, "slots"},
		{"unknown constraint", func(m *document.Manifest) { m.Contributes.Constraints = []string{"x"} }, "constraints"},
		{"bad handler", func(m *document.Manifest) { m.Contributes.Handlers = []string{"a b"} }, "handlers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckDeclaredCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := action.CheckDeclared(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
