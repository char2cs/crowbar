package look_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestShellRestartWaitsForTheRestoredPanesAndDrafts(t *testing.T) {
	held := []observe.Element{
		{ID: "pane:t1", Text: "Terminal", States: []string{"selected"}},
		{ID: "pane:p2", Text: "Chat"},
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
		{name: "the shown pane returns unfocused", relaunched: []observe.Element{{ID: "pane:t1", Text: "Terminal"}, held[1]}, wantErr: context.DeadlineExceeded},
		{name: "another pane never returns", relaunched: []observe.Element{held[0]}, wantErr: context.DeadlineExceeded},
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
	errBoom := errors.New("boom")
	r := fakerig.New()
	r.FailOn["snapshot"] = errBoom
	job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), errBoom)
	require.NotContains(t, r.Ops(), "restart")
}

func TestShellRestartWaitsForAStepWithNothingOpen(t *testing.T) {
	dialog := []observe.Element{{ID: "modal", Text: "new-thread"}}
	popover := []observe.Element{{ID: "popover", Text: "theme"}}
	tests := []struct {
		name   string
		queued [][]observe.Element
		want   int
	}{
		{name: "nothing open at the middle", want: 2},
		{name: "a dialog at the middle", queued: [][]observe.Element{dialog}, want: 3},
		{name: "a popover until the last step", queued: [][]observe.Element{popover, popover}, want: 4},
		{name: "a dialog that closes after the last step", queued: [][]observe.Element{dialog, dialog, dialog, dialog}, want: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Queued = tc.queued
			job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(4), []script.Check{{Stream: "x"}})
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
			require.Equal(t, tc.want, keysBeforeRestart(r.Ops()))
		})
	}
}

func keysBeforeRestart(
	ops []string,
) (
	keys int,
) {
	for _, op := range ops[:slices.Index(ops, "restart")] {
		if op == "key:k" {
			keys++
		}
	}
	return keys
}

func TestShellRestartFailsWhenADialogStaysOpen(t *testing.T) {
	r := fakerig.New()
	r.Elements = []observe.Element{{ID: "modal", Text: "new-thread"}}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(ctx, job), context.DeadlineExceeded)
	require.NotContains(t, r.Ops(), "restart")
}

func TestShellRestartWaitsForTheThreadComposer(t *testing.T) {
	held := []observe.Element{
		{ID: "pane:p1", Text: "# hello"},
		{ID: "pane-kind:p1", Text: "core.chat"},
	}
	tests := []struct {
		name     string
		composer string
		wantErr  error
	}{
		{name: "the composer is back", composer: `[{"name":"Message the agent"}]`},
		{name: "the composer never returns", composer: "[]", wantErr: context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Elements, r.PaneText = held, tc.composer
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(2), []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(ctx, job), tc.wantErr)
			require.Contains(t, r.Ops(), "query:Message the agent")
		})
	}
}
