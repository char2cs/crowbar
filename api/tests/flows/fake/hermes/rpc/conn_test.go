package rpc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestAConnectionThatDropsMidAskEndsTheTurnAndFreesTheSession(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: ask\n    message: ok?\n")
	session := r.Client.Create()
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))
	r.Client.NextRequest()
	require.NoError(t, r.Client.WS.Close())

	next := r.Dial()
	require.Eventually(t, func() bool {
		return testkit.ErrorOf(next.Submit(session, "again")) == nil
	}, testkit.Wait, testkit.Wait/100)
}

func TestAnAnswerNobodyAwaitsIsIgnored(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: text\n    text: hi\n")

	r.Client.Answer(map[string]any{"id": "srv-99"}, map[string]any{})

	require.Equal(t, map[string]any{}, r.Client.Call("client.capabilities", map[string]any{})["result"])
}
