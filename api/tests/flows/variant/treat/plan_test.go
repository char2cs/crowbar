package treat_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/treat"
)

func TestTreatmentsPerVariant(t *testing.T) {
	two := []script.Step{playbook.Post("first"), playbook.Post("second")}
	then := []script.Check{{Stream: "done"}}
	sample := arrange.Fixture{Extension: "sample"}
	marked := playbook.Post("first")
	marked.ID = treat.ReinstallStep
	tests := []struct {
		name    string
		variant condition.Variant
		given   []arrange.Fixture
		steps   []script.Step
		want    []string
	}{
		{
			name:    "steady and the environment variants add nothing",
			variant: condition.VariantProviderHang,
			want:    []string{"open", "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "shell restart lands between the steps",
			variant: condition.VariantShellRestart,
			want:    []string{"open", "resolve:first", "do:/first", "snapshot", "restart", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "net drop lands between the steps",
			variant: condition.VariantNetDrop,
			want:    []string{"open", "resolve:first", "do:/first", "inject:net-drop:", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "ext-off disables the bundled git first",
			variant: condition.VariantExtOff,
			want:    append(append([]string{"open"}, offTree("git")...), "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"),
		},
		{
			name:    "ext-on-after-off turns it on again before when",
			variant: condition.VariantExtOnAfterOff,
			given:   []arrange.Fixture{sample},
			want:    append(append(append(append([]string{"open"}, offTree("workflow")...), "enable:workflow"), readOf()...), "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"),
		},
		{
			name:    "ext-crash crashes first and checks the engine after",
			variant: condition.VariantExtCrash,
			want:    []string{"open", "crash:git", "resolve:first", "do:/first", "resolve:second", "do:/second", "healthy", "read:done", "close"},
		},
		{
			name:    "ext-uninstall-reinstall happens at the step marked for it",
			variant: condition.VariantExtReinstall,
			given:   []arrange.Fixture{sample},
			steps:   []script.Step{marked, playbook.Post("second")},
			want:    []string{"open", "resolve:first", "do:/first", "disable:workflow", "uninstall:workflow", "install:workflow", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "ext-uninstall-reinstall happens after when",
			variant: condition.VariantExtReinstall,
			given:   []arrange.Fixture{sample},
			want:    []string{"open", "resolve:first", "do:/first", "resolve:second", "do:/second", "disable:workflow", "uninstall:workflow", "install:workflow", "read:done", "close"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			job := playbook.Job(tc.variant, stepsOr(tc.steps, two), then, tc.given...)
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
			require.Equal(t, tc.want, r.Ops())
		})
	}
}

func stepsOr(
	steps []script.Step,
	fallback []script.Step,
) []script.Step {
	if steps != nil {
		return steps
	}
	return fallback
}

func offTree(
	extension string,
) []string {
	return append(append(readOf(), "disable:"+extension), readOf()...)
}

func readOf() []string {
	return []string{"resolve:space.list", "do:/space.list", "resolve:home.folder.list", "do:/home.folder.list", "resolve:home.thread.list", "do:/home.thread.list"}
}

func TestTreatmentFailuresAreNamedAfterTheVariant(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		variant condition.Variant
		failOn  string
		given   []arrange.Fixture
	}{
		{name: "disable", variant: condition.VariantExtOff, failOn: "disable:git"},
		{name: "enable", variant: condition.VariantExtOnAfterOff, failOn: "enable:git"},
		{name: "crash", variant: condition.VariantExtCrash, failOn: "crash:git"},
		{name: "disable before uninstall", variant: condition.VariantExtReinstall, failOn: "disable:workflow", given: []arrange.Fixture{{Extension: "sample"}}},
		{name: "uninstall", variant: condition.VariantExtReinstall, failOn: "uninstall:workflow", given: []arrange.Fixture{{Extension: "sample"}}},
		{name: "install", variant: condition.VariantExtReinstall, failOn: "install:workflow", given: []arrange.Fixture{{Extension: "sample"}}},
		{name: "restart", variant: condition.VariantShellRestart, failOn: "restart"},
		{name: "net drop", variant: condition.VariantNetDrop, failOn: "inject:net-drop:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.FailOn[tc.failOn] = errBoom
			job := playbook.Job(tc.variant, []script.Step{playbook.Post("first")}, []script.Check{{Stream: "done"}}, tc.given...)
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), errBoom)
			require.NotContains(t, r.Ops(), "read:done")
		})
	}
}
