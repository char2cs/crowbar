package look_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
)

func TestPanesWithoutAShellReportErrNoShell(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
	}{
		{name: "pane.eval", step: script.Step{PaneEval: &inspect.PaneEval{Label: "composer", Script: "focus()"}}},
		{name: "pane.query", step: script.Step{PaneQuery: &inspect.PaneQuery{Label: "chat", Expect: "hi"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, double.RunWithoutShell(t, tc.step), desk.ErrNoShell)
		})
	}
}
