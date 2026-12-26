package redeliver_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/stream"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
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
		{name: "a subject that owns no folder to delete", events: []string{"folder.deleted"}, bug: model.ForeignBug, wantErr: redeliver.ErrNoOwnedFolder},
		{name: "a subject whose viewer subscription is refused", events: []string{"thread.opened"}, bug: model.RefuseBug, wantErr: stream.ErrSubscriptionRefused},
		{name: "a handler that duplicates on a thread rename", bug: model.DupBug, events: []string{"thread.changed"}, wantErr: tree.ErrDuplicate},
		{name: "a handler that duplicates on redelivery", bug: model.DupBug, events: both, wantErr: tree.ErrDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, tt.bug)
			subj.Events = tt.events
			require.ErrorIs(t, redeliver.Redeliver(ctx, sess, subj), tt.wantErr)
		})
	}
}

func TestRedeliverLeavesNoSpaceOpen(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Events = []string{"space.opened", "thread.created"}
	require.NoError(t, redeliver.Redeliver(ctx, sess, subj))
	require.Empty(t, model.ReadState(t, sess).Spaces)
}

func TestMain(m *testing.M) {
	world.Main(m)
}
