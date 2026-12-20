package continuation_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
)

func TestPendingMintsIDsNamespacedToTheExtension(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  string
	}{
		{name: "first wait", owner: git, want: "git/w-1"},
		{name: "second wait of another extension", owner: other, want: "other/w-2"},
		{name: "third wait", owner: git, want: "git/w-3"},
	}
	table := continuation.New(newFakeClock())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, table.Pending(tc.owner, timeout, []byte(fallback), topic))
		})
	}
}

func TestPendingPrunesWaitsPastTheirDeadline(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	stale := table.Pending(git, time.Second, []byte(fallback), topic)
	clock.now = clock.now.Add(time.Minute)
	table.Pending(git, timeout, []byte(fallback), topic)
	require.Error(t, table.Complete(git, stale, []byte("late")))
}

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
	table.Pending(git, timeout, nil, topic)
	table.Pending(git, timeout, nil, "worktree-b")
	table.Pending(git, timeout, nil, topic)
	table.Pending(other, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, table.List(tc.owner, tc.topic))
		})
	}
}

func TestListSkipsCompletedAndExpiredWaits(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	done := table.Pending(git, timeout, nil, topic)
	table.Pending(git, time.Second, nil, topic)
	live := table.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Complete(git, done, []byte("x")))
	clock.now = clock.now.Add(10 * time.Second)
	require.Equal(t, []string{live}, table.List(git, topic))
}
