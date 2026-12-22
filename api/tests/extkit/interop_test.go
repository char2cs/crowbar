package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
)

func TestInterop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "calls and events reach the consumer and stop at once with the provider off"},
		{name: "an event that never arrives", mode: "deaf", wantErr: extkit.ErrNoDelivery},
		{name: "a provider reported on while off", mode: "stale-available", wantErr: extkit.ErrInteropAnswer},
		{name: "a call to a provider that is off that answers", mode: "no-error-off", wantErr: extkit.ErrNotUnavailable},
		{name: "a call to a provider that is off that hangs", mode: "slow-off", wantErr: extkit.ErrNotUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			err := extkit.Interop(ctx, sess, crowbar.CasesSubject("forge"), crowbar.CasesSubject("consumer"))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
