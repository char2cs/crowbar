package browser_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	accessbrowser "github.com/char2cs/crowbar/api/internal/app/access/browser"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

const threadID = "thread-1"

type fakePeer struct {
	respond func(id string) []byte
	session workbench.Session
}

func (p *fakePeer) Send(raw []byte) error {
	frame := map[string]any{}
	if err := json.Unmarshal(raw, &frame); err != nil {
		return err
	}
	if p.respond != nil {
		id, _ := frame["id"].(string)
		p.session.Receive(p.respond(id))
	}
	return nil
}

func tabsFrame(tabs ...map[string]any) []byte {
	raw, _ := json.Marshal(map[string]any{"type": "tabs", "tabs": tabs})
	return raw
}

func responseFrame(
	id string,
	result string,
	errText string,
) []byte {
	raw, _ := json.Marshal(map[string]any{
		"type": "response", "id": id, "ok": errText == "",
		"result": json.RawMessage(result), "error": errText,
	})
	return raw
}

func okReply(result string) func(id string) []byte {
	return func(id string) []byte {
		return responseFrame(id, result, "")
	}
}

func failReply(errText string) func(id string) []byte {
	return func(id string) []byte {
		return responseFrame(id, "null", errText)
	}
}

type doCase struct {
	name        string
	tab         string
	reply       func(id string) []byte
	wantErrIs   error
	wantErrText string
	want        string
}

func (c doCase) check(
	t *testing.T,
	result json.RawMessage,
	err error,
) {
	t.Helper()
	if c.wantErrIs != nil {
		require.ErrorIs(t, err, c.wantErrIs)
		return
	}
	if c.wantErrText != "" {
		require.ErrorContains(t, err, c.wantErrText)
		return
	}
	require.NoError(t, err)
	require.JSONEq(t, c.want, string(result))
}

func TestBridgeAccess_DoRoutesThroughTheAttachedPeer(t *testing.T) {
	tests := []doCase{
		{
			name:  "default tab returns the peer's result",
			reply: okReply(`{"title":"x"}`),
			want:  `{"title":"x"}`,
		},
		{
			name:      "unknown tab is refused",
			tab:       "missing",
			wantErrIs: workbench.ErrUnknownTab,
		},
		{
			name:        "peer error is returned",
			reply:       failReply("boom"),
			wantErrText: "browser: boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := accessbrowser.New(workbench.New())
			peer := &fakePeer{respond: tt.reply}
			peer.session = access.Attach(peer)
			peer.session.Receive(tabsFrame(map[string]any{"id": "t1", "chatId": threadID}))

			result, err := access.Do(context.Background(), threadID, "open", tt.tab, nil)

			tt.check(t, result, err)
		})
	}
}

func TestBridgeAccess_TabsListsOnlyTheThreadsTabs(t *testing.T) {
	access := accessbrowser.New(workbench.New())
	session := access.Attach(&fakePeer{})
	session.Receive(tabsFrame(
		map[string]any{"id": "t1", "chatId": threadID},
		map[string]any{"id": "t2", "chatId": "thread-2"},
	))

	require.JSONEq(t, `[{"id":"t1","chatId":"thread-1"}]`, string(access.Tabs(threadID)))
	require.JSONEq(t, `[]`, string(access.Tabs("nobody")))
}
