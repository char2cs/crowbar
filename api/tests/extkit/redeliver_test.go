package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRedeliver(t *testing.T) {
	both := []string{"space.opened", "thread.created"}
	every := []string{"space.opened", "thread.created", "thread.changed", "thread.moved", "thread.opened", "folder.deleted", "fs.changed"}
	tests := []struct {
		name    string
		bug     string
		events  []string
		wantErr error
	}{
		{name: "a handler that checks state before acting", events: both},
		{name: "a handler that checks state on every engine event", events: every},
		{name: "a handler that survives a folder deletion killed at every write", events: []string{"folder.deleted"}},
		{name: "a subject that owns no folder to delete", events: []string{"folder.deleted"}, bug: foreignBug, wantErr: extkit.ErrNoOwnedFolder},
		{name: "a subject whose viewer subscription is refused", events: []string{"thread.opened"}, bug: refuseBug, wantErr: extkit.ErrSubscriptionRefused},
		{name: "a handler that duplicates on a thread rename", bug: dupBug, events: []string{"thread.changed"}, wantErr: extkit.ErrDuplicate},
		{name: "a handler that duplicates on redelivery", bug: dupBug, events: both, wantErr: extkit.ErrDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			subject.Events = tt.events
			require.ErrorIs(t, session.Redeliver(ctx, subject), tt.wantErr)
		})
	}
}

func TestRedeliverLeavesNoSpaceOpen(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Events = []string{"space.opened", "thread.created"}
	require.NoError(t, session.Redeliver(ctx, subject))
	require.Empty(t, readWorld(t, session).Spaces)
}
