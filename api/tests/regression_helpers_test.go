//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/char2cs/crowbar/api/tests/kit"
)

const composerPrefix = "❯ "

type typedChat struct {
	h        *harness
	imported importedRepo
	fake     kit.FakeProvider
	chatID   string
	launch   kit.Launch
	session  string
}

func newTypedChat(t *testing.T, composer kit.Composer) typedChat {
	t.Helper()
	h := newHarness(t)
	c := typedChat{h: h, imported: importWritableWorkspace(t, h)}
	composer.Prefix = composerPrefix
	c.fake = kit.InstallFakeProvider(t, h.home, kit.FakeSpec{Base: "claude", Composer: &composer})
	c.chatID, c.launch = createFakeChat(t, h, c.imported, c.fake)
	c.session = argAfter(c.launch.Argv, "--session-id")
	require.NotEmpty(t, c.session)
	c.hook(t, "session_start", map[string]any{"source": "startup"})
	col := uniseg.StringWidth(composerPrefix)
	if !composer.CaretHome {
		col += uniseg.StringWidth(composer.Draft)
	}
	c.awaitCursor(t, col)
	return c
}

func (c typedChat) hook(t *testing.T, event string, payload map[string]any) {
	t.Helper()
	payload["session_id"] = c.session
	postSessionHook(t, c.launch, c.h.url+repoBase(c.imported), "claude", event, payload)
}

func (c typedChat) awaitCursor(t *testing.T, col int) {
	t.Helper()
	sessionID := getAgentChat(t, c.h, repoBase(c.imported), c.chatID).TerminalSessionID
	require.NotEmpty(t, sessionID)
	screens, ok := c.h.eng.Terminal.(interface {
		ScreenState(sessionID string) (terminal.ScreenState, error)
	})
	require.True(t, ok, "the terminal engine reports screen state")
	tap := kit.AttachPTY(t, c.h.eng.Terminal, sessionID)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	kit.Await(t, ctx, "the composer painted", func() (terminal.ScreenState, bool) {
		st, err := screens.ScreenState(sessionID)
		return st, err == nil && st.BracketedPaste && st.CursorCol == col
	}, tap.Signal())
}

func (c typedChat) pending(t *testing.T) []ledger.Prompt {
	t.Helper()
	return chatState(t, c.h, c.chatID).PendingPrompts()
}

func postPrompt(t *testing.T, h *harness, imported importedRepo, chatID, text, requestID string) int {
	t.Helper()
	body, err := json.Marshal(map[string]string{"text": text, "clientRequestId": requestID})
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		h.url+repoBase(imported)+"/chats/"+chatID+"/prompts", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.server.Client().Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return resp.StatusCode
}

func untilSettled(t *testing.T, h *harness, chatID, requestID string) ledger.PromptSettled {
	t.Helper()
	var settled []ledger.PromptSettled
	require.Eventually(t, func() bool {
		settled = settledAs(t, chatRows(t, h, chatID), requestID)
		return len(settled) > 0
	}, 10*time.Second, 10*time.Millisecond, "the prompt was never settled")
	return settled[0]
}
