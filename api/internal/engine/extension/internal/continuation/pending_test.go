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
