package slot

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	ownerA domain.ExtensionID = "a"
	ownerB domain.ExtensionID = "b"

	waitDeadline = 5 * time.Second
	waitInterval = time.Millisecond
)

func waiting(
	table Table,
) (
	count int,
) {
	queue, _ := table.(*quota)
	queue.mu.Lock()
	defer queue.mu.Unlock()
	return len(queue.queue)
}

func enqueue(
	table Table,
	owner domain.ExtensionID,
	lane Lane,
	admitted chan<- domain.ExtensionID,
) {
	go func() {
		if err := table.Acquire(context.Background(), owner, lane); err != nil {
			return
		}
		admitted <- owner
		table.Release(owner)
	}()
}

func TestTable_ForegroundTakesTheNextSlot(t *testing.T) {
	table := NewTable(8, 1)
	require.NoError(t, table.Acquire(context.Background(), ownerA, Foreground))
	admitted := make(chan domain.ExtensionID, 2)

	enqueue(table, ownerA, Background, admitted)
	require.Eventually(t, func() bool { return waiting(table) == 1 }, waitDeadline, waitInterval)
	enqueue(table, ownerB, Foreground, admitted)
	require.Eventually(t, func() bool { return waiting(table) == 2 }, waitDeadline, waitInterval)

	table.Release(ownerA)
	require.Equal(t, ownerB, <-admitted)
	require.Equal(t, ownerA, <-admitted)
}

func TestTable_WaitsForASlot(t *testing.T) {
	tests := []struct {
		name     string
		perOwner int
		total    int
		second   domain.ExtensionID
	}{
		{name: "per extension limit", perOwner: 1, total: 8, second: ownerA},
		{name: "total limit", perOwner: 8, total: 1, second: ownerB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := NewTable(tt.perOwner, tt.total)
			require.NoError(t, table.Acquire(context.Background(), ownerA, Foreground))
			admitted := make(chan domain.ExtensionID, 1)

			enqueue(table, tt.second, Foreground, admitted)
			require.Eventually(t, func() bool { return waiting(table) == 1 }, waitDeadline, waitInterval)
			select {
			case <-admitted:
				require.Fail(t, "admitted before a slot was free")
			default:
			}

			table.Release(ownerA)
			require.Equal(t, tt.second, <-admitted)
		})
	}
}

func TestTable_AcquireGivesUpWithItsContext(t *testing.T) {
	table := NewTable(1, 1)
	require.NoError(t, table.Acquire(context.Background(), ownerA, Foreground))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := table.Acquire(ctx, ownerA, Foreground)

	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, waiting(table))
}
