package inspect_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestPaneEvalValidate(t *testing.T) {
	tests := []struct {
		name    string
		eval    inspect.PaneEval
		wantErr error
	}{
		{name: "label and script", eval: inspect.PaneEval{Label: "Chat", Script: "1"}},
		{name: "no label", eval: inspect.PaneEval{Script: "1"}, wantErr: kind.ErrMissingField},
		{name: "no script", eval: inspect.PaneEval{Label: "Chat"}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.eval.Validate(), tc.wantErr)
		})
	}
}
