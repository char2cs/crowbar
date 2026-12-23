package touch_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestPasteSetsTheClipboardThenPressesThePasteChord(t *testing.T) {
	tests := []struct {
		name  string
		paste gesture.StepPaste
		want  []string
	}{
		{name: "text", paste: gesture.StepPaste{Text: "hello"}, want: []string{"clipboard-text:hello", "key:mod+v"}},
		{name: "image", paste: gesture.StepPaste{Image: "/shot.png"}, want: []string{"clipboard-image:/shot.png", "key:mod+v"}},
		{name: "a fixture image", paste: gesture.StepPaste{Image: "${fixture.icon.png}"}, want: []string{"clipboard-image:/data/icon.png", "key:mod+v"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Testdata = "/data"
			job := playbook.Job(condition.VariantSteady, []script.Step{{Paste: &tc.paste}}, []script.Check{{Stream: "x"}})
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
			require.Subset(t, r.Ops(), tc.want)
			require.Less(t, slices.Index(r.Ops(), tc.want[0]), slices.Index(r.Ops(), tc.want[1]))
		})
	}
}

func TestPasteWithoutAShellReportsErrNoShell(t *testing.T) {
	step := script.Step{Paste: &gesture.StepPaste{Text: "hello"}}
	require.ErrorIs(t, fakerig.RunWithoutShell(step), desk.ErrNoShell)
}
