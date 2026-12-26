package continuation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
)

func TestListReturnsOpenWaitsOfTheOwnerOnTheTopic(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		topic string
		want  []string
	}{
		{name: "owner and topic", owner: git, topic: topic, want: []string{"git/w-1", "git/w-3"}},
		{name: "other topic", owner: git, topic: "worktree-b", want: []string{"git/w-2"}},
		{name: "other extension", owner: other, topic: topic, want: []string{"other/w-4"}},
		{name: "nothing open", owner: git, topic: "none", want: []string{}},
	}
	table := continuation.New(newFakeClock())
	table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(git, timeout, nil, "worktree-b")
	table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(other, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, table.Waiter.List(tc.owner, tc.topic))
		})
	}
}

func TestListSkipsCompletedAndExpiredWaits(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	done := table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(git, time.Second, nil, topic)
	live := table.Waiter.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Settler.Complete(git, done, []byte("x")))
	clock.now = clock.now.Add(10 * time.Second)
	require.Equal(t, []string{live}, table.Waiter.List(git, topic))
}
