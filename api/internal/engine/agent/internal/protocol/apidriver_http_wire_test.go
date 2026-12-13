package protocol_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestApidriverHTTPWire_ReplyAnswersAnAskThroughItsReplyRequest(t *testing.T) {
	srv := testutil.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	<-srv.StreamOpened()
	srv.Event("1", "approval", `{"approval_id":"a7"}`)
	ev := nextApidriverEvent(t, drv)

	require.NoError(t, drv.Reply(ev.AskID, []byte(`{"decision":"allow"}`)))

	require.Contains(t, postedApidriverBodies(srv), `/runs/r1/answers/a7 {"decision":"allow"}`)
}

func TestApidriverHTTPWire_ReplyRefusesAMalformedAskID(t *testing.T) {
	srv := testutil.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)

	err := drv.Reply([]byte(`not json`), []byte(`{}`))

	require.ErrorContains(t, err, "ask id")
}
