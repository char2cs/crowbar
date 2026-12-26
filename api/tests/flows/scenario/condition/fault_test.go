package condition_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

func TestFaultValidate(t *testing.T) {
	tests := []struct {
		name    string
		fault   condition.Fault
		wantErr error
	}{
		{name: "kill9", fault: condition.Fault{Kind: condition.FaultKill9, On: "tool.started"}},
		{name: "restart", fault: condition.Fault{Kind: condition.FaultRestart}},
		{name: "net drop", fault: condition.Fault{Kind: condition.FaultNetDrop}},
		{name: "engine error", fault: condition.Fault{Kind: condition.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 2}},
		{name: "engine error without op", fault: condition.Fault{Kind: condition.FaultEngineError, Status: 503, Times: 1}, wantErr: condition.ErrBadFaultFields},
		{name: "engine error with a success status", fault: condition.Fault{Kind: condition.FaultEngineError, Op: "GET /x", Status: 200, Times: 1}, wantErr: condition.ErrBadFaultFields},
		{name: "engine error that never fires", fault: condition.Fault{Kind: condition.FaultEngineError, Op: "GET /x", Status: 500}, wantErr: condition.ErrBadFaultFields},
		{name: "corrupt ledger", fault: condition.Fault{Kind: condition.FaultCorruptLedger, On: "7a110000-0000-4000-8000-000000000022"}},
		{name: "corrupt ledger without a chat", fault: condition.Fault{Kind: condition.FaultCorruptLedger}, wantErr: condition.ErrNoCorruptChat},
		{name: "unknown", fault: condition.Fault{Kind: "meteor"}, wantErr: condition.ErrUnknownFault},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fault.Validate(), tc.wantErr)
		})
	}
}
