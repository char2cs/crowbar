package ledger_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fired(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestStore_WatchIsWokenByTheNextCommitToThatChatOnly(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)

	st, changed, err := s.Watch(ctx, "c1")
	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r2", "b"))
	require.NoError(t, err)
	_, _, err = s.Do(ctx, "c1", func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return nil, nil
	})
	require.NoError(t, err)
	assert.False(t, fired(changed), "another chat's commit, or a decision with no rows, changes nothing")

	_, _, err = s.Append(ctx, "c1", started(t, "r1"))
	require.NoError(t, err)
	assert.True(t, fired(changed))
	st, again, err := s.Watch(ctx, "c1")
	require.NoError(t, err)
	assert.Empty(t, st.PendingPrompts())
	assert.False(t, fired(again), "each commit arms a fresh signal")

	require.NoError(t, s.Forget(ctx, "c1"))
	assert.True(t, fired(again), "a forgotten chat wakes its watchers")
}
