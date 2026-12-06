package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestFaultValidate(t *testing.T) {
	tests := []struct {
		name    string
		fault   scenario.Fault
		wantErr error
	}{
		{name: "kill9", fault: scenario.Fault{Kind: scenario.FaultKill9, On: "tool.started"}},
		{name: "restart", fault: scenario.Fault{Kind: scenario.FaultRestart}},
		{name: "net drop", fault: scenario.Fault{Kind: scenario.FaultNetDrop}},
		{name: "unknown", fault: scenario.Fault{Kind: "meteor"}, wantErr: scenario.ErrUnknownFault},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fault.Validate(), tc.wantErr)
		})
	}
}
