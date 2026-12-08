package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestPasteValidate(t *testing.T) {
	tests := []struct {
		name    string
		paste   scenario.StepPaste
		wantErr error
	}{
		{name: "text", paste: scenario.StepPaste{Text: "hello"}},
		{name: "image", paste: scenario.StepPaste{Image: "shot.png"}},
		{name: "nothing", paste: scenario.StepPaste{}, wantErr: scenario.ErrPasteSource},
		{name: "both", paste: scenario.StepPaste{Text: "a", Image: "b.png"}, wantErr: scenario.ErrPasteSource},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.paste.Validate(), tc.wantErr)
		})
	}
}
