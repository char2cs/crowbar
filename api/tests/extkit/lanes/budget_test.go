package lanes_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/faults"
	"github.com/char2cs/crowbar/api/tests/extkit/lanes"
	"github.com/stretchr/testify/require"
)

func TestLimits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "memory and time overruns fail the call, count a crash and discard the instance"},
		{name: "an overrun the engine lets through", mode: "tolerant", wantErr: lanes.ErrLimitIgnored},
		{name: "an instance kept after the trap", mode: "leaky", wantErr: lanes.ErrLimitAftermath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			err := lanes.Limits(ctx, sess, crowbar.CasesSubject(faults.FaultyExtension))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
