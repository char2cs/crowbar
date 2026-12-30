package command_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

type testCheckCase struct {
	name    string
	command command.Declaration
	bad     bool
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"valid", command.Declaration{ID: "a.c", Title: "C", When: []string{"space"}}, false},
		{"bad id", command.Declaration{ID: "a c", Title: "C", When: []string{"space"}}, true},
		{"missing title", command.Declaration{ID: "a.c", When: []string{"space"}}, true},
		{"bad when", command.Declaration{ID: "a.c", Title: "C", When: []string{"never"}}, true},
		{"no when", command.Declaration{ID: "a.c", Title: "C"}, true},
		{"several places", command.Declaration{ID: "a.c", Title: "C", When: []string{"folder", "own-thread"}}, false},
		{"one place twice", command.Declaration{ID: "a.c", Title: "C", When: []string{"folder", "folder"}}, true},
		{"opens a command of Crowbar", command.Declaration{ID: "a.c", Title: "C", When: []string{"thread"}, Opens: &open.Contribution{Command: "tabs.newTerminal"}}, false},
		{"opens a command of nobody", command.Declaration{ID: "a.c", Title: "C", When: []string{"thread"}, Opens: &open.Contribution{Command: "tabs.gone"}}, true},
		{"opens a tab", command.Declaration{ID: "a.c", Title: "C", When: []string{"thread"}, Opens: &open.Contribution{IDETab: "t"}}, false},
		{"opens a modal", command.Declaration{ID: "a.c", Title: "C", When: []string{"thread"}, Opens: &open.Contribution{Modal: "m"}}, true},
		{"opens an undeclared tab", command.Declaration{ID: "a.c", Title: "C", When: []string{"thread"}, Opens: &open.Contribution{IDETab: "x"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	err := command.Check([]command.Declaration{tt.command}, open.Targets{Modals: []string{"m"}, IDETabs: []string{"t"}})

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
