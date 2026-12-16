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
		{name: "engine error", fault: scenario.Fault{Kind: scenario.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 2}},
		{name: "engine error without op", fault: scenario.Fault{Kind: scenario.FaultEngineError, Status: 503, Times: 1}, wantErr: scenario.ErrBadFaultFields},
		{name: "engine error with a success status", fault: scenario.Fault{Kind: scenario.FaultEngineError, Op: "GET /x", Status: 200, Times: 1}, wantErr: scenario.ErrBadFaultFields},
		{name: "engine error that never fires", fault: scenario.Fault{Kind: scenario.FaultEngineError, Op: "GET /x", Status: 500}, wantErr: scenario.ErrBadFaultFields},
		{name: "corrupt ledger", fault: scenario.Fault{Kind: scenario.FaultCorruptLedger, On: "7a110000-0000-4000-8000-000000000022"}},
		{name: "corrupt ledger without a chat", fault: scenario.Fault{Kind: scenario.FaultCorruptLedger}, wantErr: scenario.ErrNoCorruptChat},
		{name: "unknown", fault: scenario.Fault{Kind: "meteor"}, wantErr: scenario.ErrUnknownFault},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fault.Validate(), tc.wantErr)
		})
	}
}
