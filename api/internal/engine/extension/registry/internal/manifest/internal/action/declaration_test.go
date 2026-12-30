package action_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func valid(
	t *testing.T,
) (
	parsed document.Manifest,
) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &parsed))
	return parsed
}

func requireRejected(
	t *testing.T,
	err error,
	key string,
) {
	t.Helper()
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, key)
}

type testCheckActionsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckActions(t *testing.T) {
	tests := []testCheckActionsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"bad id", func(m *document.Manifest) { m.Contributes.Actions[0].ID = "a b" }, "actions[0].id"},
		{"bad surface", func(m *document.Manifest) { m.Contributes.Actions[0].Surface = "x" }, "actions[0].surface"},
		{"bad placement", func(m *document.Manifest) { m.Contributes.Actions[0].Placement = "x" }, "actions[0].placement"},
		{"bad on", func(m *document.Manifest) { m.Contributes.Actions[0].On = "x" }, "actions[0].on"},
		{"missing label", func(m *document.Manifest) { m.Contributes.Actions[0].Label = "" }, "actions[0].label"},
		{"bad order", func(m *document.Manifest) { m.Contributes.Actions[0].Order = "nowhere" }, "actions[0].order"},
		{"directory input without a title", func(m *document.Manifest) {
			m.Contributes.Actions[0].Input = &action.Input{Directory: &action.DirectoryInput{Submit: "go"}}
		}, "input.title"},
		{"confirm without a body", func(m *document.Manifest) { m.Contributes.Actions[0].Confirm = &action.Confirm{Title: "T"} }, "confirm.body"},
		{"hover item with a parent", func(m *document.Manifest) { m.Contributes.Actions[0].Parent = "git.lock" }, "actions[0].parent"},
		{"parent that is not declared", func(m *document.Manifest) { m.Contributes.Actions[4].Parent = "git.missing" }, "actions[4].parent"},
		{"opens nothing", func(m *document.Manifest) { m.Contributes.Actions[0].Opens = &open.Targets{} }, "actions[0].opens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckActionsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := action.CheckActions(listing(parsed), parsed.Contributes.Actions, pages(parsed))

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func pages(
	parsed document.Manifest,
) open.Pages {
	return open.Pages{
		Modals:   page.ModalIDs(parsed.Contributes.Modals),
		IDETabs:  page.TabIDs(parsed.Contributes.IDETabs),
		Sidebars: page.SidebarIDs(parsed.Contributes.Sidebars),
	}
}
