//go:build integration

package tests

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repoattachments "github.com/char2cs/crowbar/api/internal/app/repositories/chat/attachments"
	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/char2cs/crowbar/api/tests/kit"
)

const composerPrefix = "❯ "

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

func (c typedChat) send(t *testing.T, text, requestID string) {
	t.Helper()
	require.Equal(t, http.StatusOK, postPrompt(t, c.h, c.imported, c.chatID, text, requestID))
}

func (c typedChat) pending(t *testing.T) []ledger.Prompt {
	t.Helper()
	return chatState(t, c.h, c.chatID).PendingPrompts()
}

func TestRegression_AnIdlePromptIsTypedIntoTheRunningCLI(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	requestID := uuid.NewString()

	c.send(t, "rename the helper", requestID)

	assert.Equal(t, []string{"rename the helper"}, c.launch.AwaitSubmitted(t, 1))
	assert.Equal(t, []string{c.launch.RunnerID}, c.fake.LaunchedRunners(t), "the CLI is launched once")
	live := getAgentChat(t, c.h, repoBase(c.imported), c.chatID).LiveRunnerID
	assert.Equal(t, c.launch.RunnerID, live)
	assert.Equal(t, c.launch.PID, c.fake.AwaitLaunch(t, live).PID, "the same process took the prompt")
	pending := c.pending(t)
	require.Len(t, pending, 1)
	assert.Equal(t, ledger.DeliveryType, pending[0].Delivery)

	c.hook(t, "user_prompt", map[string]any{"prompt": "rename the helper"})

	assert.Empty(t, c.pending(t), "the hook delivered it")
	turn, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running)
	assert.Equal(t, requestID, turn.RequestID, "the typed prompt opened its own turn")
}

func TestRegression_ATypedPromptAnotherPromptOvertookSettles(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	requestID := uuid.NewString()
	c.send(t, "rename the helper", requestID)
	c.launch.AwaitSubmitted(t, 1)

	c.hook(t, "user_prompt", map[string]any{"prompt": "halfrename the helper"})

	st := chatState(t, c.h, c.chatID)
	assert.Empty(t, st.PendingPrompts(), "nothing is left waiting for a hook that will not come")
	p, ok := st.Receipt(requestID)
	require.True(t, ok)
	assert.Equal(t, ledger.PromptStatusSettled, p.Status)
	assert.Equal(t, ledger.ReasonNotAcknowledged, p.Reason)
	turn, running := st.RunningTurn()
	require.True(t, running)
	assert.Empty(t, turn.RequestID, "the turn is the provider's own prompt")

	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "done"})
	c.send(t, "next", uuid.NewString())
	assert.Equal(t, []string{"rename the helper", "next"}, c.launch.AwaitSubmitted(t, 2), "the chat takes the next send")
}

func TestRegression_AFaintSuggestionIsTypedOver(t *testing.T) {
	c := newTypedChat(t, kit.Composer{Ghost: "run the tests"})

	c.send(t, "rename the helper", uuid.NewString())

	assert.Equal(t, []string{"rename the helper"}, c.launch.AwaitSubmitted(t, 1))
	assert.Len(t, c.fake.LaunchedRunners(t), 1, "the CLI is not relaunched")
}

func TestRegression_ATypedAttachmentIsReceivedAsThePromptSent(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	dir := worktreepath.AttachmentsDir(c.h.home, c.chatID)
	name, _, err := repoattachments.Store(dir, "ab12", "shot.png", []byte("png"))
	require.NoError(t, err)
	text := "![shot](chats/" + c.chatID + "/attachments/" + name + ") what is this"
	requestID := uuid.NewString()

	c.send(t, text, requestID)

	submitted := c.launch.AwaitSubmitted(t, 1)
	assert.Equal(t, []string{" ![shot](" + filepath.ToSlash(filepath.Join(dir, name)) + ") what is this"}, submitted)
	c.hook(t, "user_prompt", map[string]any{"prompt": submitted[0]})
	assert.Empty(t, c.pending(t))
	turn, _ := chatState(t, c.h, c.chatID).RunningTurn()
	assert.Equal(t, requestID, turn.RequestID)
}

func TestRegression_AnUntypeablePromptStillRestartsTheCLI(t *testing.T) {
	for name, tc := range map[string]struct {
		composer kit.Composer
		text     string
	}{
		"a draft in the box":        {composer: kit.Composer{Draft: "half"}, text: "hello"},
		"a draft behind the cursor": {composer: kit.Composer{Draft: "half", CaretHome: true}, text: "hello"},
		"a slash command":           {text: "/compact"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newTypedChat(t, tc.composer)

			c.send(t, tc.text, uuid.NewString())

			require.Eventually(t, func() bool { return len(c.fake.LaunchedRunners(t)) == 2 },
				10*time.Second, 10*time.Millisecond, "the CLI is relaunched with the prompt")
			assert.Empty(t, c.launch.Submitted(t), "nothing was typed into the first CLI")
		})
	}
}

func TestRegression_AResentTypedPromptIsTypedOnce(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	requestID := uuid.NewString()
	c.send(t, "once only", requestID)
	c.send(t, "once only", requestID)
	c.launch.AwaitSubmitted(t, 1)
	c.hook(t, "user_prompt", map[string]any{"prompt": "once only"})
	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "done"})

	c.send(t, "next", uuid.NewString())

	assert.Equal(t, []string{"once only", "next"}, c.launch.AwaitSubmitted(t, 2))
	assert.Len(t, c.fake.LaunchedRunners(t), 1)
}

func TestRegression_ALongPromptReachesTheCLIWholeAndIsDelivered(t *testing.T) {
	c := newTypedChat(t, kit.Composer{PasteOnly: true})
	text := strings.Repeat("a line of a long multi-line message, with words\n\n", 300) + "the end"
	requestID := uuid.NewString()

	c.send(t, text, requestID)

	assert.Equal(t, []string{text}, c.launch.AwaitSubmitted(t, 1), "the CLI submitted every byte")
	c.hook(t, "user_prompt", map[string]any{
		"prompt": "\n\n<pasted_content id=\"e049\">\n" + text + "\n</pasted_content id=\"e049\">\n", "prompt_id": "P1",
	})
	assert.Empty(t, c.pending(t), "the CLI's receipt of the paste delivered it")
	turn, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running)
	assert.Equal(t, requestID, turn.RequestID)
}

func TestRegression_APromptSentDuringATurnIsHandedToTheCLIAtOnce(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	first := uuid.NewString()
	c.send(t, "count to ten", first)
	c.launch.AwaitSubmitted(t, 1)
	c.hook(t, "user_prompt", map[string]any{"prompt": "count to ten", "prompt_id": "P1"})
	second := uuid.NewString()

	c.send(t, "then say hi", second)

	assert.Equal(t, []string{"count to ten", "then say hi"}, c.launch.AwaitSubmitted(t, 2))
	assert.Len(t, c.fake.LaunchedRunners(t), 1, "the running CLI took it")
	c.hook(t, "user_prompt", map[string]any{"prompt": "then say hi", "prompt_id": "P1"})
	st := chatState(t, c.h, c.chatID)
	assert.Empty(t, st.PendingPrompts(), "the CLI's receipt hands it over")
	p, ok := st.Receipt(second)
	require.True(t, ok)
	assert.Equal(t, ledger.PromptStatusSettled, p.Status)
	assert.True(t, p.Consumed)
	turn, running := st.RunningTurn()
	require.True(t, running, "the running turn goes on")
	assert.Equal(t, first, turn.RequestID)

	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "1 to 10. hi", "prompt_id": "P1"})

	_, running = chatState(t, c.h, c.chatID).RunningTurn()
	assert.False(t, running)
}

func TestRegression_APromptSentDuringACompactionIsHandedToTheCLIAtOnce(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.hook(t, "compact_pre", map[string]any{"trigger": "manual", "prompt_id": "P0"})
	open, _ := chatState(t, c.h, c.chatID).Compaction()
	require.True(t, open, "precondition: the chat is compacting")
	requestID := uuid.NewString()

	c.send(t, "say hi", requestID)

	assert.Equal(t, []string{"say hi"}, c.launch.AwaitSubmitted(t, 1))
	c.hook(t, "compact_post", map[string]any{"trigger": "manual", "prompt_id": "P0"})
	c.hook(t, "user_prompt", map[string]any{"prompt": "say hi", "prompt_id": "P2"})
	turn, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running)
	assert.Equal(t, requestID, turn.RequestID)
}

func (c typedChat) answers(t *testing.T) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, r := range ledgerRows(t, c.h, c.chatID) {
		if r.Kind != ledger.KindAssistantText {
			continue
		}
		body, err := ledger.DecodeBody[ledger.AssistantText](r)
		require.NoError(t, err)
		if !slices.Contains(out[r.TurnID], body.MessageID) {
			out[r.TurnID] = append(out[r.TurnID], body.MessageID)
		}
	}
	return out
}

func TestRegression_AQueuedPromptTheCLIRunsUnannouncedIsItsOwnWorkingTurn(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.send(t, "count to three", uuid.NewString())
	c.launch.AwaitSubmitted(t, 1)
	c.hook(t, "user_prompt", map[string]any{"prompt": "count to three", "prompt_id": "P1"})
	first, _ := chatState(t, c.h, c.chatID).RunningTurn()
	c.send(t, "then say MANGO", uuid.NewString())
	c.launch.AwaitSubmitted(t, 2)
	c.hook(t, "user_prompt", map[string]any{"prompt": "then say MANGO", "prompt_id": "P1"})
	c.hook(t, "message_delta", map[string]any{
		"prompt_id": "P1", "turn_id": "T1", "message_id": "M1",
		"index": 0, "final": true, "delta": "1, 2, 3",
	})
	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "1, 2, 3", "prompt_id": "P1"})

	c.hook(t, "message_delta", map[string]any{
		"prompt_id": "P2", "turn_id": "T2", "message_id": "M2",
		"index": 0, "final": true, "delta": "MANGO",
	})

	second, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running, "the chat works while the CLI answers")
	assert.NotEqual(t, first.ID, second.ID)

	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "MANGO", "prompt_id": "P2"})
	c.hook(t, "message_delta", map[string]any{
		"prompt_id": "P2", "turn_id": "T2", "message_id": "M2",
		"index": 0, "final": true, "delta": "MANGO",
	})

	_, running = chatState(t, c.h, c.chatID).RunningTurn()
	assert.False(t, running, "a late answer of the ended turn opens nothing")
	assert.Equal(t, map[string][]string{first.ID: {"M1"}, second.ID: {"M2"}}, c.answers(t), "each answer is its own turn's")
}

func (c typedChat) settledAs(t *testing.T, requestID, reason string) {
	t.Helper()
	p, ok := chatState(t, c.h, c.chatID).Receipt(requestID)
	require.True(t, ok)
	assert.Equal(t, ledger.PromptStatusSettled, p.Status)
	assert.Equal(t, reason, p.Reason)
}

func TestRegression_EveryPromptSentDuringATurnIsHandedToTheCLIAtOnce(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.send(t, "count to ten", uuid.NewString())
	c.launch.AwaitSubmitted(t, 1)
	c.hook(t, "user_prompt", map[string]any{"prompt": "count to ten", "prompt_id": "P1"})
	mango, kiwi := uuid.NewString(), uuid.NewString()

	c.send(t, "then say MANGO", mango)
	c.send(t, "then say KIWI", kiwi)

	assert.Equal(t, []string{"count to ten", "then say MANGO", "then say KIWI"}, c.launch.AwaitSubmitted(t, 3))
	require.Len(t, c.pending(t), 2, "each waits for its own receipt")
	c.hook(t, "user_prompt", map[string]any{"prompt": "then say MANGO", "prompt_id": "P1"})
	c.hook(t, "user_prompt", map[string]any{"prompt": "then say KIWI", "prompt_id": "P1"})
	assert.Empty(t, c.pending(t))
	c.settledAs(t, mango, ledger.ReasonJoinedTurn)
	c.settledAs(t, kiwi, ledger.ReasonJoinedTurn)
}

func TestRegression_EveryPromptSentDuringACompactionIsHandedOverAndOpensItsOwnTurn(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.hook(t, "compact_pre", map[string]any{"trigger": "manual", "prompt_id": "P0"})
	pear, plum := uuid.NewString(), uuid.NewString()

	c.send(t, "say PEAR", pear)
	c.send(t, "say PLUM", plum)

	assert.Equal(t, []string{"say PEAR", "say PLUM"}, c.launch.AwaitSubmitted(t, 2))
	c.hook(t, "compact_post", map[string]any{"trigger": "manual", "prompt_id": "P0"})
	c.hook(t, "user_prompt", map[string]any{"prompt": "say PEAR", "prompt_id": "P2"})
	turn, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running)
	assert.Equal(t, pear, turn.RequestID)
	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "PEAR", "prompt_id": "P2"})
	c.hook(t, "user_prompt", map[string]any{"prompt": "say PLUM", "prompt_id": "P3"})
	turn, running = chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running)
	assert.Equal(t, plum, turn.RequestID)
	assert.Empty(t, c.pending(t))
}

func TestRegression_ACommandWaitsWhileATypedPromptIsWithTheCLI(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.send(t, "say hi", uuid.NewString())
	c.launch.AwaitSubmitted(t, 1)

	status := postPrompt(t, c.h, c.imported, c.chatID, "/cost", uuid.NewString())

	assert.Equal(t, http.StatusConflict, status, "a command waits for the prompt the CLI holds")
	assert.Equal(t, []string{c.launch.RunnerID}, c.fake.LaunchedRunners(t), "the CLI is not relaunched")
}

func TestRegression_AStopInterruptsTheCLIAndItsQueueKeepsThePromptItHolds(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.send(t, "count to 600", uuid.NewString())
	c.launch.AwaitSubmitted(t, 1)
	c.hook(t, "user_prompt", map[string]any{"prompt": "count to 600", "prompt_id": "P1"})
	lemon := uuid.NewString()
	c.send(t, "then say LEMON", lemon)
	c.launch.AwaitSubmitted(t, 2)

	require.NoError(t, c.h.raw(http.MethodPost, repoBase(c.imported)+"/chats/"+c.chatID+"/stop", nil, http.StatusNoContent).Body.Close())

	c.launch.AwaitInterrupted(t, 1)
	assert.Equal(t, c.launch.RunnerID, getAgentChat(t, c.h, repoBase(c.imported), c.chatID).LiveRunnerID,
		"the CLI is interrupted, not ended")
	_, running := chatState(t, c.h, c.chatID).RunningTurn()
	assert.False(t, running)
	require.Len(t, c.pending(t), 1, "the CLI's own queue decides whether it runs")

	c.hook(t, "user_prompt", map[string]any{"prompt": "then say LEMON", "prompt_id": "P1"})
	c.hook(t, "message_delta", map[string]any{
		"prompt_id": "P2", "turn_id": "T2", "message_id": "M2",
		"index": 0, "final": true, "delta": "LEMON",
	})
	turn, running := chatState(t, c.h, c.chatID).RunningTurn()
	require.True(t, running, "the CLI runs it")
	assert.Equal(t, lemon, turn.RequestID)
	c.hook(t, "turn_stop", map[string]any{"last_assistant_message": "LEMON", "prompt_id": "P2"})

	_, running = chatState(t, c.h, c.chatID).RunningTurn()
	assert.False(t, running)
	assert.Empty(t, c.pending(t))
	assert.Equal(t, []string{"M2"}, c.answers(t)[turn.ID])
}

func TestRegression_PromptsTheCLIJoinsIntoOneReceiptAreEachDeliveredOnce(t *testing.T) {
	c := newTypedChat(t, kit.Composer{})
	c.hook(t, "compact_pre", map[string]any{"trigger": "manual", "prompt_id": "P0"})
	cherry, melon := uuid.NewString(), uuid.NewString()
	c.send(t, "Say CHERRY.", cherry)
	c.send(t, "Then say MELON.", melon)
	c.launch.AwaitSubmitted(t, 2)
	c.hook(t, "compact_post", map[string]any{"trigger": "manual", "prompt_id": "P0"})

	c.hook(t, "user_prompt", map[string]any{"prompt": "Say CHERRY.Then say MELON.", "prompt_id": "P2"})

	st := chatState(t, c.h, c.chatID)
	assert.Empty(t, st.PendingPrompts())
	turn, running := st.RunningTurn()
	require.True(t, running)
	assert.Equal(t, cherry, turn.RequestID)
	c.settledAs(t, melon, ledger.ReasonJoinedTurn)
	for _, r := range ledgerRows(t, c.h, c.chatID) {
		if r.Kind == ledger.KindUserMessage {
			body, err := ledger.DecodeBody[ledger.UserMessage](r)
			require.NoError(t, err)
			assert.Equal(t, ledger.OriginCrowbar, body.Origin, "the words are recorded once, as sent")
		}
	}
}
