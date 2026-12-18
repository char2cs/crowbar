package httpclient_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestReply_SendsTheAskIDAndPayloadThroughTheNamedRequest(t *testing.T) {
	srv := testutil.NewFakeHTTP(t)
	srv.Route("POST", "/runs/r1/approval", 200, `{}`)
	c := httpclient.NewHTTPDriverClient(httpwire.HTTPDriverConfig{
		BaseURL: srv.URL,
		Requests: map[string]httpwire.HTTPDriverRequest{"approve": {
			Method: "POST", Path: "/runs/r1/approval",
			Body: map[string]any{"approval_id": "{ask_id}", "choice": "{choice}"},
		}},
	})
	t.Cleanup(func() { _ = c.Close() })

	require.NoError(t, c.Reply(t.Context(), "approve", "a9", json.RawMessage(`{"choice":"once"}`)))
	require.JSONEq(t, `{"approval_id":"a9","choice":"once"}`, srv.Requests()[0].Body)
}

func TestClose_CancelsStreamAndClosesFrames(t *testing.T) {
	c, _ := newStreaming(t, nil)
	require.NoError(t, c.Close())
	select {
	case _, ok := <-c.Frames():
		require.False(t, ok)
	case <-time.After(deadline):
		t.Fatal("frames never closed")
	}
	_, err := c.Call(t.Context(), "start", nil)
	require.Error(t, err)
	require.NoError(t, c.Close())
}

func TestClose_RacingACallThatOpensTheStreamNeverPanicsOrLeaks(t *testing.T) {
	for range 25 {
		srv := testutil.NewFakeHTTP(t)
		srv.Route("POST", "/start", 200, `{}`)
		srv.StreamAt("/events")
		c := httpclient.NewHTTPDriverClient(httpwire.HTTPDriverConfig{
			BaseURL:    srv.URL,
			Requests:   map[string]httpwire.HTTPDriverRequest{"start": {Method: "POST", Path: "/start"}},
			StreamPath: "/events",
		})
		calls := make(chan struct{})
		go func() {
			defer close(calls)
			_, _ = c.Call(t.Context(), "start", nil)
		}()
		require.NoError(t, c.Close())
		<-calls
		drainUntilClosed(t, c)
	}
}

func drainUntilClosed(
	t *testing.T,
	c *httpclient.HTTPDriverClient,
) {
	t.Helper()
	closed := make(chan struct{})
	go func() {
		for range c.Frames() {
		}
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(deadline):
		t.Fatal("frames never closed")
	}
}

func TestClose_WithoutAStreamStillClosesFrames(t *testing.T) {
	c := httpclient.NewHTTPDriverClient(httpwire.HTTPDriverConfig{BaseURL: "http://127.0.0.1:1"})
	require.NoError(t, c.Close())
	_, ok := <-c.Frames()
	require.False(t, ok)
}
