package gesture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
)

func TestPasteValidate(t *testing.T) {
	tests := []struct {
		name    string
		paste   gesture.StepPaste
		wantErr error
	}{
		{name: "text", paste: gesture.StepPaste{Text: "hello"}},
		{name: "image", paste: gesture.StepPaste{Image: "shot.png"}},
		{name: "nothing", paste: gesture.StepPaste{}, wantErr: gesture.ErrPasteSource},
		{name: "both", paste: gesture.StepPaste{Text: "a", Image: "b.png"}, wantErr: gesture.ErrPasteSource},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.paste.Validate(), tc.wantErr)
		})
	}
}
