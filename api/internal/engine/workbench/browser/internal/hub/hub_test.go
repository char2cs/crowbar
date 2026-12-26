package hub_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/contract"

	"github.com/stretchr/testify/require"
)

func TestCall_TabRoutesToTheWindowThatOwnsIt(t *testing.T) {
	bridge := newBridge()
	first, firstPeer := attach(bridge)
	second, secondPeer := attach(bridge)
	first.Receive(tabsFrame(t, "one", "chat1"))
	second.Receive(tabsFrame(t, "two", "chat1"))
	firstPeer.onSend = answerOK(t, first, `{}`)
	secondPeer.onSend = answerOK(t, second, `{}`)

	_, err := bridge.Do(context.Background(), "chat1", "eval", "one", nil)
	require.NoError(t, err)
	require.Equal(t, 1, firstPeer.sent())
	require.Equal(t, 0, secondPeer.sent())
}

func TestCall_WithoutATabTheOwnerOfTheThreadsTabsIsAsked(t *testing.T) {
	bridge := newBridge()
	first, firstPeer := attach(bridge)
	_, secondPeer := attach(bridge)
	first.Receive(tabsFrame(t, "one", "chat1"))
	firstPeer.onSend = answerOK(t, first, `{}`)

	_, err := bridge.Do(context.Background(), "chat1", "open", "", nil)
	require.NoError(t, err)
	require.Equal(t, 1, firstPeer.sent())
	require.Equal(t, 0, secondPeer.sent())
}

func TestCall_ThreadWithNoTabsGoesToTheNewestWindow(t *testing.T) {
	bridge := newBridge()
	first, firstPeer := attach(bridge)
	second, secondPeer := attach(bridge)
	first.Receive(tabsFrame(t, "one", "chat1"))
	secondPeer.onSend = answerOK(t, second, `{}`)

	_, err := bridge.Do(context.Background(), "chat2", "open", "", nil)
	require.NoError(t, err)
	require.Equal(t, 0, firstPeer.sent())
	require.Equal(t, 1, secondPeer.sent())
}

func TestCall_ForeignOrUnknownTabIsRefusedBeforeAnySend(t *testing.T) {
	tests := []struct {
		name  string
		tabID string
	}{
		{name: "another thread's tab", tabID: "theirs"},
		{name: "a guessed id", tabID: "guessed"},
		{name: "a path-like id", tabID: "../theirs"},
		{name: "a prefixed id", tabID: "browser-theirs"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bridge := newBridge()
			attached, peer := attach(bridge)
			attached.Receive(tabsFrame(t, "mine", "chatA", "theirs", "chatB"))
			before := peer.sent()

			_, err := bridge.Do(context.Background(), "chatA", "eval", tc.tabID, nil)
			require.ErrorIs(t, err, contract.ErrUnknownTab)
			require.Equal(t, before, peer.sent(), "a rejected call must never reach the desktop")
		})
	}
}

func TestCall_ScopeComesFromTheCallNotTheArgs(t *testing.T) {
	bridge := newBridge()
	attached, peer := attach(bridge)
	peer.onSend = answerOK(t, attached, `{"tab":"t1"}`)

	out, err := bridge.Do(
		context.Background(),
		"chat1",
		"open",
		"",
		[]byte(`{"chatId":"forged"}`),
	)
	require.NoError(t, err)
	require.JSONEq(t, `{"tab":"t1"}`, string(out))
	require.Equal(t, "chat1", peer.frameAt(0)["chatId"])
	require.Equal(t, "open", peer.frameAt(0)["op"])
}
