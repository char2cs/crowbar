package interop_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/interop"
)

func TestInterop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "calls and events reach the consumer and stop at once with the provider off"},
		{name: "an event that never arrives", mode: "deaf", wantErr: interop.ErrNoDelivery},
		{name: "a provider reported on while off", mode: "stale-available", wantErr: interop.ErrInteropAnswer},
		{name: "a call to a provider that is off that answers", mode: "no-error-off", wantErr: interop.ErrNotUnavailable},
		{name: "a call to a provider that is off that hangs", mode: "slow-off", wantErr: interop.ErrNotUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			err := interop.Interop(ctx, sess, crowbar.CasesSubject("forge"), crowbar.CasesSubject("consumer"))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
