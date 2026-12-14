package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestLimits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "memory and time overruns fail the call, count a crash and discard the instance"},
		{name: "an overrun the engine lets through", mode: "tolerant", wantErr: extkit.ErrLimitIgnored},
		{name: "an instance kept after the trap", mode: "leaky", wantErr: extkit.ErrLimitAftermath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, session := casesSession(t, tt.mode)
			err := session.Limits(ctx, casesSubject(extkit.FaultyExtension))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
