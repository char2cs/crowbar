package continuation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestCompleteAndFailRefuseWhatTheCallerDoesNotOwn(t *testing.T) {
	tests := []struct {
		name  string
		owner domain.ExtensionID
		id    string
	}{
		{name: "another extension", owner: other, id: "git/w-1"},
		{name: "unknown id", owner: git, id: "git/w-99"},
	}
	table := continuation.New(newFakeClock())
	table.Pending(git, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name+" complete", func(t *testing.T) {
			require.ErrorIs(t, table.Complete(tc.owner, tc.id, nil), fault.ErrInvalid)
		})
		t.Run(tc.name+" fail", func(t *testing.T) {
			require.ErrorIs(t, table.Fail(tc.owner, tc.id, "no"), fault.ErrInvalid)
		})
	}
}

func TestCompleteSettlesOnlyOnce(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Complete(git, id, []byte("first")))
	require.ErrorIs(t, table.Complete(git, id, []byte("second")), fault.ErrInvalid)
	value, err := table.Await(context.Background(), id, timeout)
	require.NoError(t, err)
	require.Equal(t, []byte("first"), value)
}

func TestFailEndsTheParkedCallWithAnError(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Fail(git, id, "worktree removed"))
	_, err := table.Await(context.Background(), id, timeout)
	require.ErrorIs(t, err, fault.ErrFailed)
	require.ErrorContains(t, err, "worktree removed")
}
