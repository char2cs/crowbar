package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAConnectionThatDropsMidAskEndsTheTurnAndFreesTheSession(t *testing.T) {
	r := newRig(t, "steps:\n  - do: ask\n    message: ok?\n")
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	r.client.nextRequest()
	require.NoError(t, r.client.ws.Close())

	next := r.dial()
	require.Eventually(t, func() bool {
		return errorOf(next.submit(session, "again")) == nil
	}, wait, wait/100)
}

func TestAnAnswerNobodyAwaitsIsIgnored(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")

	r.client.answer(map[string]any{"id": "srv-99"}, map[string]any{})

	require.Equal(t, map[string]any{}, r.client.call("client.capabilities", map[string]any{})["result"])
}
