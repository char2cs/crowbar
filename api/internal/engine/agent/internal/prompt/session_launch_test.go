package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestSendAfterALostSessionLaunchesFreshAndSaysSo(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	lost, err := ledger.Lose(w.state(t), "claude", "s-1", "refused", runnerOne)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, lost...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.True(t, w.spawner.inputs[0].Launch.AfterLoss)
}
