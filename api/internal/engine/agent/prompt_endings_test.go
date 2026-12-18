package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestPromptEndings_AMarkedEndingEndsTheRunner(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	runner := session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}
	require.NoError(t, stages.Live.Table.Add(runner))
	endings := agent.NewPromptEndings(w.agent)

	first := endings.MarkEnding(runner, exit.Displaced)
	err := endings.EndMarked(t.Context(), runner)

	require.NoError(t, err)
	assert.True(t, first)
	_, live := stages.Live.Table.ByRunner("r1")
	assert.False(t, live)
}
