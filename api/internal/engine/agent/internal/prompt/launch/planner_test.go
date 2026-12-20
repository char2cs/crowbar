package launch_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendAfterALostSessionLaunchesFreshAndSaysSo(t *testing.T) {
	w := world.New(t, "claude")
	w.Append(t, ledger.KindSessionBound, "", session.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: runner.CauseAssigned,
	})
	lost, err := runner.Lose(w.State(t), "claude", "s-1", "refused", world.RunnerOne)
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, lost...)
	require.NoError(t, err)

	_, err = w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	assert.True(t, w.Spawner.Inputs[0].Launch.AfterLoss)
}
