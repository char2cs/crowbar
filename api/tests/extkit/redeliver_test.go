package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRedeliver(t *testing.T) {
	both := []string{"space.opened", "thread.created"}
	tests := []struct {
		name    string
		bug     string
		events  []string
		wantErr error
	}{
		{name: "a handler that checks state before acting", events: both},
		{name: "a handler that duplicates on redelivery", bug: "dup", events: both, wantErr: extkit.ErrDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			subject.Events = tt.events
			require.ErrorIs(t, session.Redeliver(ctx, subject), tt.wantErr)
		})
	}
}
