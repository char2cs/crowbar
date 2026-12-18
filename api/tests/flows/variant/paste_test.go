package variant_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestPasteSetsTheClipboardThenPressesThePasteChord(t *testing.T) {
	tests := []struct {
		name  string
		paste scenario.StepPaste
		want  []string
	}{
		{name: "text", paste: scenario.StepPaste{Text: "hello"}, want: []string{"clipboard-text:hello", "key:mod+v"}},
		{name: "image", paste: scenario.StepPaste{Image: "/shot.png"}, want: []string{"clipboard-image:/shot.png", "key:mod+v"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			job := jobOf(scenario.VariantSteady, []scenario.Step{{Paste: &tc.paste}}, []scenario.Check{{Stream: "x"}})
			require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
			require.Subset(t, r.ops(), tc.want)
			require.Less(t, slices.Index(r.ops(), tc.want[0]), slices.Index(r.ops(), tc.want[1]))
		})
	}
}

func TestPasteWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Paste: &scenario.StepPaste{Text: "hello"}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
