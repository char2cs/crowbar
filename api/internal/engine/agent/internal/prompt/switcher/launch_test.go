package switcher_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendWithSwitchRevivesTheLastProviderOfAThreadWithNoLiveRunner(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)

	_, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "", nil)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
}

func TestSendWithSwitchOfAThreadThatNoLongerRecordsItsProviderFails(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)
	record := w.Records.Rows[world.ThreadID]
	record.ProviderID = ""
	w.Records.Rows[world.ThreadID] = record

	_, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "", nil)

	require.ErrorIs(t, err, submission.ErrProviderUnknown)
}
