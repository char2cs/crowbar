//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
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

func newTypedChat(t *testing.T) typedChat {
	t.Helper()
	h := newHarness(t)
	c := typedChat{h: h, imported: importWritableWorkspace(t, h)}
	c.fake = kit.InstallFakeProvider(t, h.home, kit.FakeSpec{Base: "claude", Composer: &kit.Composer{Prefix: composerPrefix}})
	c.chatID, c.launch = createFakeChat(t, h, c.imported, c.fake)
	c.session = argAfter(c.launch.Argv, "--session-id")
	require.NotEmpty(t, c.session)
	c.hook(t, "session_start", map[string]any{"source": "startup"})
	c.awaitCursor(t, uniseg.StringWidth(composerPrefix))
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

type chatSessionView struct {
	LiveRunnerID  string                  `json:"liveRunnerId"`
	Conversations []agentChatConversation `json:"conversations"`
}

func readChatSession(t *testing.T, h *harness, imported importedRepo, chatID string) chatSessionView {
	t.Helper()
	var view chatSessionView
	h.get(repoBase(imported)+"/chats/"+chatID, &view)
	return view
}

func (v chatSessionView) sessionIDs() []string {
	out := make([]string, 0, len(v.Conversations))
	for _, c := range v.Conversations {
		out = append(out, c.SessionID)
	}
	return out
}

func argAfter(argv []string, flag string) string {
	for i, arg := range argv {
		if arg == flag && i+1 < len(argv) {
			return argv[i+1]
		}
	}
	return ""
}

func postSessionHook(t *testing.T, l kit.Launch, hookBase, provider, event string, payload map[string]any) {
	t.Helper()
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	resp := l.PostHook(t, hookBase, provider, event, raw) //nolint:bodyclose // PostHook closes the body and returns a buffered copy
	require.Equal(t, http.StatusOK, resp.StatusCode, event)
}

func completeTurn(t *testing.T, h *harness, l kit.Launch, hookBase, provider, session, prompt string) {
	t.Helper()
	postSessionHook(t, l, hookBase, provider, "session_start", map[string]any{"session_id": session, "source": "startup"})
	postSessionHook(t, l, hookBase, provider, "user_prompt", map[string]any{"session_id": session, "prompt": prompt})
	postSessionHook(t, l, hookBase, provider, "message_delta", map[string]any{
		"session_id": session, "turn_id": uuid.NewString(), "message_id": uuid.NewString(),
		"index": 0, "final": true, "delta": "ok",
	})
	postSessionHook(t, l, hookBase, provider, "turn_stop", map[string]any{"session_id": session, "last_assistant_message": "ok"})
	h.QuiesceReactors()
}

func promptLaunch(
	t *testing.T, h *harness, imported importedRepo, fake kit.FakeProvider, chatID, text, provider string,
) kit.Launch {
	t.Helper()
	body := map[string]string{"text": text, "clientRequestId": uuid.NewString()}
	if provider != "" {
		body["provider"] = provider
	}
	resp := h.raw(http.MethodPost, repoBase(imported)+"/chats/"+chatID+"/prompts", body, http.StatusOK)
	require.NoError(t, resp.Body.Close())
	h.QuiesceReactors()
	live := getAgentChat(t, h, repoBase(imported), chatID).LiveRunnerID
	require.NotEmpty(t, live, "a prompt to a dormant chat launches a CLI")
	return fake.AwaitLaunch(t, live)
}

func killAndAwaitExit(t *testing.T, h *harness, feed *sidebarFeed, chatID string, l kit.Launch) {
	t.Helper()
	l.Kill(t)
	feed.awaitRunnerGone(chatID, l.RunnerID)
	h.QuiesceReactors()
}

type turnChat struct {
	h        *harness
	imported importedRepo
	fake     kit.FakeProvider
	chatID   string
	launch   kit.Launch
	feed     *sidebarFeed
}

func newTurnChat(t *testing.T, h *harness) turnChat {
	t.Helper()
	c := turnChat{h: h, imported: importWritableWorkspace(t, h)}
	c.fake = kit.InstallFakeProvider(t, h.home, kit.FakeSpec{Base: "claude"})
	c.chatID, c.launch = createFakeChat(t, h, c.imported, c.fake)
	c.feed = recordSidebar(t, h)
	return c
}

func (c turnChat) hook(t *testing.T, l kit.Launch, event string, payload map[string]any) {
	t.Helper()
	payload["session_id"] = argAfter(l.Argv, "--session-id")
	if resumed := argAfter(l.Argv, "--resume"); resumed != "" {
		payload["session_id"] = resumed
	}
	postSessionHook(t, l, c.h.url+repoBase(c.imported), "claude", event, payload)
}

func (c turnChat) startTurn(t *testing.T, l kit.Launch, promptID string) {
	t.Helper()
	c.hook(t, l, "user_prompt", map[string]any{"prompt": "typed " + promptID, "prompt_id": promptID})
	require.True(t, c.working(t), "precondition: turn %s is running", promptID)
}

func (c turnChat) working(t *testing.T) bool {
	t.Helper()
	var chat struct {
		Working bool `json:"working"`
	}
	c.h.get(repoBase(c.imported)+"/chats/"+c.chatID, &chat)
	return chat.Working
}

func chatDeadLetters(t *testing.T, h *harness) int {
	t.Helper()
	var health struct {
		ChatDeadLetters *int `json:"chatDeadLetters"`
	}
	h.get("/v0/health", &health)
	require.NotNil(t, health.ChatDeadLetters, "the health route reports the dead-letter count")
	return *health.ChatDeadLetters
}
