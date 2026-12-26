package exclusion_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLiveLocksExcludePerThread(t *testing.T) {
	locks := exclusion.NewLocks()
	unlock, err := locks.Lock(context.Background(), "t1")
	require.NoError(t, err)

	other, err := locks.Lock(context.Background(), "t2")
	require.NoError(t, err)
	other()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = locks.Lock(ctx, "t1")
	require.ErrorIs(t, err, context.Canceled)

	unlock()
	unlock()
	again, err := locks.Lock(context.Background(), "t1")
	require.NoError(t, err)
	again()
}

func TestLiveLocksHandOverToWaiter(t *testing.T) {
	locks := exclusion.NewLocks()
	unlock, err := locks.Lock(context.Background(), "t1")
	require.NoError(t, err)

	acquired := make(chan func())
	go func() {
		next, lockErr := locks.Lock(context.Background(), "t1")
		assert.NoError(t, lockErr)
		acquired <- next
	}()
	unlock()
	next := <-acquired
	next()
}
