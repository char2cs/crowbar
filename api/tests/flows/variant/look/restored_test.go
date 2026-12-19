package look_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestShellRestartWaitsForTheRestoredPanesAndDrafts(t *testing.T) {
	held := []observe.Element{
		{ID: "pane:t1", Text: "Terminal", States: []string{"selected"}},
		{ID: "modal", Text: "new-thread"},
		{ID: "modal-field:prompt", Text: "draft text"},
		{ID: "tab:1", Text: "ignored"},
	}
	tests := []struct {
		name       string
		relaunched []observe.Element
		wantErr    error
	}{
		{name: "everything is back", relaunched: held},
		{name: "extra elements are fine", relaunched: append([]observe.Element{{ID: "toast:0"}}, held...)},
		{name: "a pane never returns", relaunched: held[1:], wantErr: context.DeadlineExceeded},
		{name: "the shown pane returns unfocused", relaunched: []observe.Element{{ID: "pane:t1", Text: "Terminal"}, held[1], held[2]}, wantErr: context.DeadlineExceeded},
		{name: "the draft text is lost", relaunched: []observe.Element{held[0], held[1], {ID: "modal-field:prompt"}}, wantErr: context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Elements, r.Relaunched = held, tc.relaunched
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(ctx, job), tc.wantErr)
		})
	}
}

func TestShellRestartNeedsNothingBackWhenNothingWasOpen(t *testing.T) {
	r := fakerig.New()
	r.Elements, r.Relaunched = []observe.Element{{ID: "toast:0"}}, nil
	job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
}

func TestShellRestartReportsASnapshotFailureBeforeRestarting(t *testing.T) {
	r := fakerig.New()
	r.FailOn["snapshot"] = boom.Err
	job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), boom.Err)
	require.NotContains(t, r.Ops(), "restart")
}
