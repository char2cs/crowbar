package variant_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestShellRestartWaitsForTheRestoredPanesAndDrafts(t *testing.T) {
	held := []variant.Element{
		{ID: "pane:t1", Text: "Terminal", States: []string{"selected"}},
		{ID: "modal", Text: "new-thread"},
		{ID: "modal-field:prompt", Text: "draft text"},
		{ID: "tab:1", Text: "ignored"},
	}
	tests := []struct {
		name       string
		relaunched []variant.Element
		wantErr    error
	}{
		{name: "everything is back", relaunched: held},
		{name: "extra elements are fine", relaunched: append([]variant.Element{{ID: "toast:0"}}, held...)},
		{name: "a pane never returns", relaunched: held[1:], wantErr: context.DeadlineExceeded},
		{name: "the shown pane returns unfocused", relaunched: []variant.Element{{ID: "pane:t1", Text: "Terminal"}, held[1], held[2]}, wantErr: context.DeadlineExceeded},
		{name: "the draft text is lost", relaunched: []variant.Element{held[0], held[1], {ID: "modal-field:prompt"}}, wantErr: context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.elements, r.relaunched = held, tc.relaunched
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			job := jobOf(scenario.VariantShellRestart, keyPresses(2), []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(ctx, job), tc.wantErr)
		})
	}
}

func TestShellRestartNeedsNothingBackWhenNothingWasOpen(t *testing.T) {
	r := newRig()
	r.elements, r.relaunched = []variant.Element{{ID: "toast:0"}}, nil
	job := jobOf(scenario.VariantShellRestart, keyPresses(2), []scenario.Check{{Stream: "x"}})
	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
}

func TestShellRestartReportsASnapshotFailureBeforeRestarting(t *testing.T) {
	r := newRig()
	r.failOn["snapshot"] = errBoom
	job := jobOf(scenario.VariantShellRestart, keyPresses(2), []scenario.Check{{Stream: "x"}})
	require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), errBoom)
	require.NotContains(t, r.ops(), "restart")
}
