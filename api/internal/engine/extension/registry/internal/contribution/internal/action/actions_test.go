package action_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func decoded(
	t *testing.T,
	source string,
) manifest.Action {
	t.Helper()
	var declared manifest.Action
	require.NoError(t, yaml.Unmarshal([]byte(source), &declared))
	return declared
}

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		declared manifest.Action
		want     action.Declaration
	}{
		{
			"plain fields",
			manifest.Action{ID: "a.x", Surface: "row", Placement: "menu", Label: "X", Icon: "i", Tooltip: "t", Order: "1", Parent: "p", On: "always", Hold: true, Retry: true},
			action.Declaration{ID: "a.x", Surface: "row", Placement: "menu", Label: "X", Icon: "i", Tooltip: "t", Order: "1", Parent: "p", On: "always", Hold: true, Retry: true},
		},
		{
			"directory input", decoded(t, "{id: a.x, input: {directory: {title: Pick, submit: a.go}}}"),
			action.Declaration{ID: "a.x", Input: &action.DirectoryInput{Title: "Pick", Submit: "a.go"}},
		},
		{"input without directory", manifest.Action{ID: "a.x", Input: &manifest.Input{}}, action.Declaration{ID: "a.x"}},
		{
			"confirm",
			manifest.Action{ID: "a.x", Confirm: &manifest.Confirm{Title: "T", Body: "B", ConfirmLabel: "Go", Destructive: true}},
			action.Declaration{ID: "a.x", Confirm: &action.Confirm{Title: "T", Body: "B", ConfirmLabel: "Go", Destructive: true}},
		},
		{"opens", manifest.Action{ID: "a.x", Opens: &manifest.Opens{Modal: "m"}}, action.Declaration{ID: "a.x", Opens: &open.Opens{Modal: "m"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, action.From(tt.declared))
		})
	}
}
