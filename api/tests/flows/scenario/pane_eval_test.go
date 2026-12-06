package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestPaneEvalValidate(t *testing.T) {
	tests := []struct {
		name    string
		eval    scenario.PaneEval
		wantErr error
	}{
		{name: "label and script", eval: scenario.PaneEval{Label: "Chat", Script: "1"}},
		{name: "no label", eval: scenario.PaneEval{Script: "1"}, wantErr: scenario.ErrMissingField},
		{name: "no script", eval: scenario.PaneEval{Label: "Chat"}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.eval.Validate(), tc.wantErr)
		})
	}
}
