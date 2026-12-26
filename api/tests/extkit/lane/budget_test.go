package lane_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/lane"
)

func TestLimits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "memory and time overruns fail the call, count a crash and discard the instance"},
		{name: "an overrun the engine lets through", mode: "tolerant", wantErr: lane.ErrLimitIgnored},
		{name: "an instance kept after the trap", mode: "leaky", wantErr: lane.ErrLimitAftermath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			err := lane.Limits(ctx, sess, crowbar.CasesSubject(fault.FaultyExtension))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
