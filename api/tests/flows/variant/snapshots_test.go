package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestShellChecks(t *testing.T) {
	absent := false
	elements := []variant.Element{
		{ID: "tab-1", Text: "Chat one", States: []string{"selected"}},
		{ID: "send", Text: "Send", States: []string{"disabled"}},
	}
	tests := []struct {
		name    string
		check   scenario.ShellCheck
		wantErr error
	}{
		{name: "present", check: scenario.ShellCheck{ID: "tab-1"}},
		{name: "text and state", check: scenario.ShellCheck{ID: "tab-1", Text: "Chat", State: scenario.StateSelected}},
		{name: "text through a reference", check: scenario.ShellCheck{ID: "tab-1", Text: "${label}"}},
		{name: "absent as expected", check: scenario.ShellCheck{ID: "gone", Present: &absent}},
		{name: "missing", check: scenario.ShellCheck{ID: "gone"}, wantErr: variant.ErrUnexpected},
		{name: "present when absence was expected", check: scenario.ShellCheck{ID: "tab-1", Present: &absent}, wantErr: variant.ErrUnexpected},
		{name: "wrong text", check: scenario.ShellCheck{ID: "tab-1", Text: "Other"}, wantErr: variant.ErrUnexpected},
		{name: "wrong state", check: scenario.ShellCheck{ID: "send", State: scenario.StateBusy}, wantErr: variant.ErrUnexpected},
		{name: "an unresolved id", check: scenario.ShellCheck{ID: "${nope}"}, wantErr: variant.ErrUnresolved},
		{name: "an unresolved text", check: scenario.ShellCheck{ID: "tab-1", Text: "${nope}"}, wantErr: variant.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.elements = elements
			steps := []scenario.Step{{Get: &scenario.Call{Action: "label"}, Capture: map[string]string{"label": "/label"}}}
			r.body = `{"data":{"label":"Chat"}}`
			job := jobOf(scenario.VariantSteady, steps, []scenario.Check{{Shell: &tc.check}})
			require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestShellChecksNeedAShellAndASnapshot(t *testing.T) {
	r := newRig()
	r.shellless = true
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{Shell: &scenario.ShellCheck{ID: "x"}}})
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), variant.ErrNoShell)
}

func TestShellChecksReportASnapshotFailure(t *testing.T) {
	r := newRig()
	r.failOn["snapshot"] = errBoom
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{Shell: &scenario.ShellCheck{ID: "x"}}})
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), errBoom)
}
