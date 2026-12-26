package feed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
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

func TestChatReaderList_ListsTheThreadsOfOneSpaceWithTheirTitles(t *testing.T) {
	reader := feed.NewChatReader(listed{{ID: "t1", Title: "First"}}, noTurns{})

	found, err := reader.List(t.Context(), "s1")
	other, otherErr := reader.List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Equal(t, []thread.Summary{{ID: "t1", Title: "First"}}, found)
	assert.Empty(t, other)
}

func TestChatReaderReadChatLog_ReadsAThreadAndRefusesOneThatIsGone(t *testing.T) {
	reader := feed.NewChatReader(listed{{ID: "t1"}}, noTurns{})

	turns, err := reader.ReadChatLog(t.Context(), "t1")
	_, missing := reader.ReadChatLog(t.Context(), "nope")

	require.NoError(t, err)
	assert.Empty(t, turns)
	require.Error(t, missing)
}
