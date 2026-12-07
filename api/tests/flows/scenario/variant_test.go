package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestVariantValidate(t *testing.T) {
	tests := []struct {
		name    string
		variant scenario.Variant
		wantErr error
	}{
		{name: "steady", variant: scenario.VariantSteady},
		{name: "shell restart", variant: scenario.VariantShellRestart},
		{name: "ext off", variant: scenario.VariantExtOff},
		{name: "ext on after off", variant: scenario.VariantExtOnAfterOff},
		{name: "ext crash", variant: scenario.VariantExtCrash},
		{name: "ext reinstall", variant: scenario.VariantExtReinstall},
		{name: "disk full", variant: scenario.VariantDiskFull},
		{name: "slow fs", variant: scenario.VariantSlowFS},
		{name: "provider hang", variant: scenario.VariantProviderHang},
		{name: "net drop", variant: scenario.VariantNetDrop},
		{name: "kill9 at a step", variant: "engine-kill9-mid-turn"},
		{name: "kill9 at a step id", variant: "engine-kill9-prompt"},
		{name: "kill9 without a step", variant: "engine-kill9-", wantErr: scenario.ErrUnknownVariant},
		{name: "unknown names the vocabulary", variant: "chaos", wantErr: scenario.ErrUnknownVariant},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.variant.Validate(), tc.wantErr)
		})
	}
}

func TestVariantKill9Step(t *testing.T) {
	tests := []struct {
		name    string
		variant scenario.Variant
		want    string
		found   bool
	}{
		{name: "a step", variant: "engine-kill9-prompt", want: "prompt", found: true},
		{name: "no step", variant: "engine-kill9-"},
		{name: "another variant", variant: scenario.VariantSteady},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			step, found := tc.variant.Kill9Step()
			require.Equal(t, tc.found, found)
			require.Equal(t, tc.want, step)
		})
	}
}
