package model_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/model"
)

var (
	errNoDesktop  = errors.New("test: no desktop")
	errUnknownTab = errors.New("test: unknown tab")
)

type fakePeer struct {
	mu     sync.Mutex
	frames []map[string]any
	onSend func(frame map[string]any)
}

func (p *fakePeer) Send(raw []byte) error {
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	p.mu.Lock()
	p.frames = append(p.frames, decoded)
	p.mu.Unlock()
	if p.onSend != nil {
		p.onSend(decoded)
	}
	return nil
}

func (p *fakePeer) sent() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.frames)
}

func (p *fakePeer) frameAt(index int) map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.frames[index]
}

func neverFires(time.Duration) <-chan time.Time {
	return make(chan time.Time)
}

func newBridge() model.Bridge {
	return model.New(neverFires, errNoDesktop, errUnknownTab)
}

func attach(bridge model.Bridge) (
	session model.Session,
	peer *fakePeer,
) {
	peer = &fakePeer{}
	session = bridge.Attach(peer)
	return session, peer
}

func tabsFrame(
	t *testing.T,
	pairs ...string,
) []byte {
	t.Helper()
	items := []map[string]any{}
	for i := 0; i+1 < len(pairs); i += 2 {
		items = append(items, map[string]any{
			"id":     pairs[i],
			"chatId": pairs[i+1],
			"url":    "https://x.test/" + pairs[i],
		})
	}
	raw, err := json.Marshal(map[string]any{"type": "tabs", "tabs": items})
	require.NoError(t, err)
	return raw
}

func replyWith(
	t *testing.T,
	attached model.Session,
	body map[string]any,
) func(map[string]any) {
	t.Helper()
	return func(request map[string]any) {
		body["type"] = "response"
		body["id"] = request["id"]
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		attached.Receive(raw)
	}
}

func answerOK(
	t *testing.T,
	attached model.Session,
	result string,
) func(map[string]any) {
	t.Helper()
	return replyWith(t, attached, map[string]any{"ok": true, "result": json.RawMessage(result)})
}

func answerErr(
	t *testing.T,
	attached model.Session,
	text string,
) func(map[string]any) {
	t.Helper()
	return replyWith(t, attached, map[string]any{
		"ok":     false,
		"result": json.RawMessage("null"),
		"error":  text,
	})
}

func TestClose_FailsPendingCallsAndForgetsTabs(t *testing.T) {
	bridge := newBridge()
	attached, peer := attach(bridge)
	attached.Receive(tabsFrame(t, "a", "chat1"))
	peer.onSend = func(map[string]any) { attached.Close() }

	_, err := bridge.Call(context.Background(), "chat1", "eval", "a", nil)
	require.ErrorIs(t, err, errNoDesktop)
	require.JSONEq(t, `[]`, string(bridge.Tabs("chat1")))
}

func TestClose_LastPeerLeavesNoDesktopToRouteTo(t *testing.T) {
	bridge := newBridge()
	attached, _ := attach(bridge)
	attached.Close()

	_, err := bridge.Call(context.Background(), "chat1", "open", "", nil)
	require.ErrorIs(t, err, errNoDesktop)
}

func TestReceive_AnotherPeersAnswerDoesNotSettleTheCall(t *testing.T) {
	bridge := newBridge()
	first, firstPeer := attach(bridge)
	second, _ := attach(bridge)
	first.Receive(tabsFrame(t, "one", "chat1"))
	ctx, cancel := context.WithCancel(context.Background())
	firstPeer.onSend = func(request map[string]any) {
		answerOK(t, second, `{"stolen":true}`)(request)
		cancel()
	}

	out, err := bridge.Call(ctx, "chat1", "eval", "one", nil)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, out)
}
