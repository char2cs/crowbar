package feed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type listed []record.Record

func (l listed) Get(
	_ context.Context,
	threadID string,
) (
	record.Record,
	error,
) {
	for _, found := range l {
		if found.ID == threadID {
			return found, nil
		}
	}
	return record.Record{}, errors.New("no such thread")
}

func (l listed) ListBySpace(
	_ context.Context,
	spaceID string,
) (
	[]record.Record,
	error,
) {
	if spaceID != "s1" {
		return nil, nil
	}
	return l, nil
}

type noTurns struct{}

func (noTurns) Turns(
	context.Context,
	string,
) (
	[]chat.LedgerTurn,
	error,
) {
	return nil, nil
}

type unread struct{ ledger.Reader }

func (unread) View(
	context.Context,
	string,
	func(modelledger.State) error,
) error {
	return errUnread
}

var errUnread = errors.New("ledger unreadable")

func TestChatReaderMentioned_AnUnreadableRecordOpensNothing(t *testing.T) {
	mentioned, err := feed.NewChatReader(listed{}, noTurns{}, unread{}).Mentioned(t.Context(), "t1", "t2")

	require.ErrorIs(t, err, errUnread)
	assert.False(t, mentioned)
}

func TestChatReaderList_ListsTheThreadsOfOneSpaceWithTheirTitles(t *testing.T) {
	reader := feed.NewChatReader(listed{{ID: "t1", Title: "First"}}, noTurns{}, unread{})

	found, err := reader.List(t.Context(), "s1")
	other, otherErr := reader.List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Equal(t, []thread.Summary{{ID: "t1", Title: "First"}}, found)
	assert.Empty(t, other)
}

func TestChatReaderReadChatLog_ReadsAThreadAndRefusesOneThatIsGone(t *testing.T) {
	reader := feed.NewChatReader(listed{{ID: "t1"}}, noTurns{}, unread{})

	turns, err := reader.ReadChatLog(t.Context(), "t1")
	_, missing := reader.ReadChatLog(t.Context(), "nope")

	require.NoError(t, err)
	assert.Empty(t, turns)
	require.Error(t, missing)
}
