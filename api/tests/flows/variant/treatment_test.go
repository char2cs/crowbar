package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestTreatmentsPerVariant(t *testing.T) {
	two := []scenario.Step{post("first"), post("second")}
	then := []scenario.Check{{Stream: "done"}}
	sample := scenario.Fixture{Extension: "sample"}
	tests := []struct {
		name    string
		variant scenario.Variant
		given   []scenario.Fixture
		want    []string
	}{
		{
			name:    "steady and the environment variants add nothing",
			variant: scenario.VariantProviderHang,
			want:    []string{"open", "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "shell restart lands between the steps",
			variant: scenario.VariantShellRestart,
			want:    []string{"open", "resolve:first", "do:/first", "snapshot", "restart", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "net drop lands between the steps",
			variant: scenario.VariantNetDrop,
			want:    []string{"open", "resolve:first", "do:/first", "inject:net-drop:", "resolve:second", "do:/second", "read:done", "close"},
		},
		{
			name:    "ext-off disables the bundled git first",
			variant: scenario.VariantExtOff,
			want:    append(append([]string{"open"}, offTree("git")...), "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"),
		},
		{
			name:    "ext-on-after-off turns it on again before when",
			variant: scenario.VariantExtOnAfterOff,
			given:   []scenario.Fixture{sample},
			want:    append(append(append(append([]string{"open"}, offTree("workflow")...), "enable:workflow"), readOf()...), "resolve:first", "do:/first", "resolve:second", "do:/second", "read:done", "close"),
		},
		{
			name:    "ext-crash crashes first and checks the engine after",
			variant: scenario.VariantExtCrash,
			want:    []string{"open", "crash:git", "resolve:first", "do:/first", "resolve:second", "do:/second", "healthy", "read:done", "close"},
		},
		{
			name:    "ext-uninstall-reinstall happens after when",
			variant: scenario.VariantExtReinstall,
			given:   []scenario.Fixture{sample},
			want:    []string{"open", "resolve:first", "do:/first", "resolve:second", "do:/second", "disable:workflow", "uninstall:workflow", "install:workflow", "read:done", "close"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(tc.variant, two, then, tc.given...)))
			require.Equal(t, tc.want, r.ops())
		})
	}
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
	tests := []struct {
		name    string
		variant scenario.Variant
		failOn  string
		given   []scenario.Fixture
	}{
		{name: "disable", variant: scenario.VariantExtOff, failOn: "disable:git"},
		{name: "enable", variant: scenario.VariantExtOnAfterOff, failOn: "enable:git"},
		{name: "crash", variant: scenario.VariantExtCrash, failOn: "crash:git"},
		{name: "disable before uninstall", variant: scenario.VariantExtReinstall, failOn: "disable:workflow", given: []scenario.Fixture{{Extension: "sample"}}},
		{name: "uninstall", variant: scenario.VariantExtReinstall, failOn: "uninstall:workflow", given: []scenario.Fixture{{Extension: "sample"}}},
		{name: "install", variant: scenario.VariantExtReinstall, failOn: "install:workflow", given: []scenario.Fixture{{Extension: "sample"}}},
		{name: "restart", variant: scenario.VariantShellRestart, failOn: "restart"},
		{name: "net drop", variant: scenario.VariantNetDrop, failOn: "inject:net-drop:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.failOn[tc.failOn] = errBoom
			job := jobOf(tc.variant, []scenario.Step{post("first")}, []scenario.Check{{Stream: "done"}}, tc.given...)
			require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), errBoom)
			require.NotContains(t, r.ops(), "read:done")
		})
	}
}
