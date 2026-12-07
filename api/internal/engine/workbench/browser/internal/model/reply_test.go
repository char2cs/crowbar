package model_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCall_ResultIsReturnedToTheCaller(t *testing.T) {
	bridge := newBridge()
	attached, peer := attach(bridge)
	peer.onSend = answerOK(t, attached, `{"tab":"t1"}`)

	out, err := bridge.Call(context.Background(), "chat1", "open", "", nil)
	require.NoError(t, err)
	require.JSONEq(t, `{"tab":"t1"}`, string(out))
}

func TestCall_PeerErrorSurfaces(t *testing.T) {
	bridge := newBridge()
	attached, peer := attach(bridge)
	peer.onSend = answerErr(t, attached, "page is gone")

	_, err := bridge.Call(context.Background(), "chat1", "open", "", nil)
	require.ErrorContains(t, err, "page is gone")
}
