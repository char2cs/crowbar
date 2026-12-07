package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestPanesWithoutAShellReportErrNoShell(t *testing.T) {
	tests := []struct {
		name string
		step scenario.Step
	}{
		{name: "pane.eval", step: scenario.Step{PaneEval: &scenario.PaneEval{Label: "composer", Script: "focus()"}}},
		{name: "pane.query", step: scenario.Step{PaneQuery: &scenario.PaneQuery{Label: "chat", Expect: "hi"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, runWithoutShell(t, tc.step), variant.ErrNoShell)
		})
	}
}
