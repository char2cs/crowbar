package protocol_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/kit"
)

func TestApidriverAskID_AnAskNamesItsReplyRequestAndIdentifier(t *testing.T) {
	srv := kit.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	<-srv.StreamOpened()

	srv.Event("1", "approval", `{"approval_id":"a7"}`)

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "permission", ev.Canonical)
	require.JSONEq(t, `{"request":"answer","id":"a7"}`, string(ev.AskID))
}
