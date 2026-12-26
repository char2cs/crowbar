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
		{"valid", command.Declaration{ID: "a.c", Title: "C", When: "space"}, false},
		{"bad id", command.Declaration{ID: "a c", Title: "C", When: "space"}, true},
		{"missing title", command.Declaration{ID: "a.c", When: "space"}, true},
		{"bad when", command.Declaration{ID: "a.c", Title: "C", When: "never"}, true},
		{"opens a tab", command.Declaration{ID: "a.c", Title: "C", When: "thread", Opens: &open.Contribution{IDETab: "t"}}, false},
		{"opens a modal", command.Declaration{ID: "a.c", Title: "C", When: "thread", Opens: &open.Contribution{Modal: "m"}}, true},
		{"opens an undeclared tab", command.Declaration{ID: "a.c", Title: "C", When: "thread", Opens: &open.Contribution{IDETab: "x"}}, true},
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
