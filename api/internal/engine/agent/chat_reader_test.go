package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var (
	_ mcp.CoreThreads  = (*agent.ChatReader)(nil)
	_ mcp.CoreChatLogs = (*agent.ChatReader)(nil)
)

func TestChatReaderList_ListsTheThreadsOfOneSpaceWithTheirTitles(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	require.NoError(t, w.agent.Threads().Rename(t.Context(), "t1", "First", "user"))

	listed, err := w.agent.ChatReader().List(t.Context(), spaceID)
	other, otherErr := w.agent.ChatReader().List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Equal(t, []thread.Summary{{ID: "t1", Title: "First"}}, listed)
	assert.Empty(t, other)
}

func TestChatReaderReadChatLog_ReadsAThreadAndRefusesOneThatIsGone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	turns, err := w.agent.ChatReader().ReadChatLog(t.Context(), "t1")
	_, missing := w.agent.ChatReader().ReadChatLog(t.Context(), "nope")

	require.NoError(t, err)
	assert.Empty(t, turns)
	require.Error(t, missing)
}
