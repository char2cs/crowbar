package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func TestPromptQueue_KeepsWhatIsSentWhileAPersonIsAtTheTerminal(t *testing.T) {
	p := newPrompt(map[string]record.Record{threadID: {ID: threadID, Surface: model.SurfaceChat}})

	_, err := p.SendOrQueue(t.Context(), threadID, "hi", requestID, "", nil)

	require.NoError(t, err)
	sent, err := p.DrainQueue(t.Context(), threadID)
	require.NoError(t, err)
	assert.False(t, sent)
	require.NoError(t, p.HoldQueueOnBoot(t.Context()))
	require.NoError(t, p.ReleaseQueue(t.Context(), threadID))
	taken, err := p.Retract(t.Context(), threadID, requestID, "")
	require.NoError(t, err)
	assert.Equal(t, "hi", taken.Text)
}
