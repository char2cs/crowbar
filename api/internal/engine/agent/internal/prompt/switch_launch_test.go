package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendWithSwitchToAnotherProviderLaunchesThatProvider(t *testing.T) {
	w := newWorld(t, "claude")
	selection := &domain.ChatSelection{Model: "m1"}
	w.offers.models = []string{"m1"}

	got, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "codex", selection)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Equal(t, selection, w.spawner.inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.spawner.inputs[0].RunnerID)
	provider, _ := w.live.ByThread(threadID)
	assert.Equal(t, "codex", provider.ProviderID)
}

func TestSendWithSwitchRevivesTheLastProviderOfAThreadWithNoLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
}

func TestSendWithSwitchOfAThreadThatNoLongerRecordsItsProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	record := w.records.rows[threadID]
	record.ProviderID = ""
	w.records.rows[threadID] = record

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.ErrorIs(t, err, prompt.ErrProviderUnknown)
}
