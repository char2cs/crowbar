package protocol_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func TestCallApidriverOnce_HandshakesMakesTheOneCallAndHangsUp(t *testing.T) {
	l := newApidriverLink()

	raw, err := protocol.CallApidriverOnce(t.Context(), reconnectApidriverDescriptor(), apidriverDialer(l), "open", map[string]any{})

	require.NoError(t, err)
	require.JSONEq(t, `{"id":"s1"}`, string(raw))
	for _, want := range []string{"hello:", "ready:", "open:"} {
		l.next(t, want)
	}
	select {
	case <-l.done:
	case <-time.After(apidriverWait):
		t.Fatal("the one-off connection was left open")
	}
}

func TestCallApidriverOnce_ADialFailureNamesTheProvider(t *testing.T) {
	_, err := protocol.CallApidriverOnce(t.Context(), reconnectApidriverDescriptor(), apidriverDialer(nil), "open", nil)

	require.ErrorContains(t, err, "fake dial")
}
