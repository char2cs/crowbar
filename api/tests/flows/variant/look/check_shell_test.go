package look_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestShellChecks(t *testing.T) {
	absent := false
	elements := []observe.Element{
		{ID: "tab-1", Text: "Chat one", States: []string{"selected"}},
		{ID: "send", Text: "Send", States: []string{"disabled"}},
		{ID: "row", Text: "one"},
		{ID: "row", Text: "two"},
	}
	tests := []struct {
		name    string
		check   gesture.ShellCheck
		wantErr error
	}{
		{name: "present", check: gesture.ShellCheck{ID: "tab-1"}},
		{name: "as many as counted", check: gesture.ShellCheck{ID: "row", Count: 2}},
		{name: "listed once", check: gesture.ShellCheck{ID: "tab-1", Count: 1}},
		{name: "listed twice", check: gesture.ShellCheck{ID: "row", Count: 1}, wantErr: ledger.ErrUnexpected},
		{name: "text and state", check: gesture.ShellCheck{ID: "tab-1", Text: "Chat", State: gesture.StateSelected}},
		{name: "text through a reference", check: gesture.ShellCheck{ID: "tab-1", Text: "${label}"}},
		{name: "absent as expected", check: gesture.ShellCheck{ID: "gone", Present: &absent}},
		{name: "missing", check: gesture.ShellCheck{ID: "gone"}, wantErr: ledger.ErrUnexpected},
		{name: "present when absence was expected", check: gesture.ShellCheck{ID: "tab-1", Present: &absent}, wantErr: ledger.ErrUnexpected},
		{name: "wrong text", check: gesture.ShellCheck{ID: "tab-1", Text: "Other"}, wantErr: ledger.ErrUnexpected},
		{name: "wrong state", check: gesture.ShellCheck{ID: "send", State: gesture.StateBusy}, wantErr: ledger.ErrUnexpected},
		{name: "an unresolved id", check: gesture.ShellCheck{ID: "${nope}"}, wantErr: ledger.ErrUnresolved},
		{name: "an unresolved text", check: gesture.ShellCheck{ID: "tab-1", Text: "${nope}"}, wantErr: ledger.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Elements = elements
			steps := []script.Step{{Get: &invoke.Call{Action: "label"}, Capture: map[string]string{"label": "/label"}}}
			r.Body = `{"data":{"label":"Chat"}}`
			job := playbook.Job(condition.VariantSteady, steps, []script.Check{{Shell: &tc.check}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestShellChecksNeedAShellAndASnapshot(t *testing.T) {
	r := fakerig.New()
	r.Shellless = true
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{Shell: &gesture.ShellCheck{ID: "x"}}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), desk.ErrNoShell)
}

func TestShellChecksReportASnapshotFailure(t *testing.T) {
	errBoom := errors.New("boom")
	r := fakerig.New()
	r.FailOn["snapshot"] = errBoom
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{Shell: &gesture.ShellCheck{ID: "x"}}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), errBoom)
}

func TestShellChecksWaitForTheElementUntilTheDeadline(t *testing.T) {
	element := []observe.Element{{ID: "tab-1", Text: "Chat one"}}
	tests := []struct {
		name    string
		check   gesture.ShellCheck
		late    int
		wantErr error
	}{
		{name: "appears within the deadline", check: gesture.ShellCheck{ID: "tab-1", Deadline: time.Minute}, late: 2},
		{name: "no deadline checks once", check: gesture.ShellCheck{ID: "tab-1"}, late: 1, wantErr: ledger.ErrUnexpected},
		{name: "never appears", check: gesture.ShellCheck{ID: "tab-1", Deadline: time.Millisecond}, late: 1 << 20, wantErr: ledger.ErrUnexpected},
		{name: "an unresolved id is not retried", check: gesture.ShellCheck{ID: "${nope}", Deadline: time.Minute}, wantErr: ledger.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Elements, r.Late = element, tc.late
			job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{Shell: &tc.check}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}
