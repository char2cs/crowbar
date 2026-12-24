package chat_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func touch(
	table chat.Table,
	id string,
	state *ledger.State,
) {
	w, release := table.Acquire(id)
	w.State = state
	release()
}

func held(
	table chat.Table,
	id string,
) *ledger.State {
	w, release := table.Acquire(id)
	defer release()
	return w.State
}

func kept(
	table chat.Table,
	chats int,
) (
	count int,
) {
	for i := range chats {
		if held(table, strconv.Itoa(i)) != nil {
			count++
		}
	}
	return count
}

func TestTable_KeepsOnlyTheMostRecentIdleStates(
	t *testing.T,
) {
	table := chat.NewTable(3)
	for i := range 100 {
		touch(table, strconv.Itoa(i), &ledger.State{})
	}

	assert.Equal(t, 3, kept(table, 100))
	assert.NotNil(t, held(table, "99"))
}

func TestTable_AChatInUseOrWatchedIsNeverDropped(
	t *testing.T,
) {
	table := chat.NewTable(1)
	busy, release := table.Acquire("busy")
	busy.State = &ledger.State{}
	watched, releaseWatched := table.Acquire("watched")
	watched.State = &ledger.State{}
	watched.Changed()
	releaseWatched()
	for i := range 10 {
		touch(table, strconv.Itoa(i), &ledger.State{})
	}

	assert.NotNil(t, held(table, "watched"))
	again, releaseAgain := table.Acquire("busy")
	require.Same(t, busy, again)
	releaseAgain()
	release()
}

func TestTable_AnEntryWithoutAStateIsForgottenWhenReleased(
	t *testing.T,
) {
	table := chat.NewTable(8)
	first, release := table.Acquire("c1")
	release()

	second, releaseSecond := table.Acquire("c1")
	defer releaseSecond()

	assert.NotSame(t, first, second)
}
