package apihttp_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"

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

func nextApidriverEvent(
	t *testing.T,
	drv *apiclient.ApidriverDriver,
) apiframe.ApidriverEvent {
	t.Helper()
	select {
	case ev, ok := <-drv.Events():
		require.True(t, ok, "events closed")
		return ev
	case <-time.After(apidriverWait):
		t.Fatal("timed out waiting for an event")
		return apiframe.ApidriverEvent{}
	}
}

const (
	apidriverWait   = 5 * time.Second
	turnCompletedFx = `{"method":"turn/completed","params":{"threadId":"th-1","turn":{"id":"tn-1","items":[],"status":"completed"}}}`
	itemStartedFx   = `{"method":"item/started","params":{"item":{"type":"userMessage","id":"i-1","content":[{"type":"text","text":"hi"}]},"threadId":"th-1","turnId":"tn-1"}}`
)
