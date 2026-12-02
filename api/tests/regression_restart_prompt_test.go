//go:build integration

package tests

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/tests/kit"
)

const restartStubDescriptorYAML = `id: %s
spawn:
  cmd: "sh"
  args: ["-c", "echo launched >> %s; exec '%s'"]
  interactive_required: true
session: { resume: { arg: "--resume {id}" }, persists: turn_start }
events:
  session_start:
    in: session_start
    map: { session_id: session_id, model: model }
  user_prompt:
    in: user_prompt
    map: { message: prompt }
  compact_pre:
    in: compact_pre
    map: { session_id: session_id, trigger: trigger }
  compact_start:
    out: prompt
    send: { text: "/shrink" }
  turn_stop:
    in: turn_stop
    map: { session_id: session_id, message: last_assistant_message }
  turn_failed:
    in: turn_failed
    required: [session_id, reason]
    map: { session_id: session_id, reason: error }
runtime:
  transport: hooks
  hooks:
    format: json
model:
  available: [sonnet, opus]
  strategy: restart_tui
  apply:
    - pass_arg: { arg: "--model", value: "{model}" }
effort:
  available:
    "*": [low, high]
  strategy: restart_tui
  apply:
    - pass_arg: { arg: "--effort", value: "{effort}" }
presentation:
  prompt_submit:
    strategy: restart_tui
    fresh:
      - pass_arg: { positional: "--" }
      - pass_arg: { positional: "{message}" }
    resume:
      - pass_arg: { positional: "--" }
      - pass_arg: { positional: "{message}" }
`

type restartFixture struct {
	h        *harness
	imported importedRepo
	chatID   string
	runnerID string
	launches string
	provider string
}

func newRestartFixture(t *testing.T) restartFixture {
	t.Helper()
	h := newHarness(t)
	f := restartFixture{h: h, provider: "restartstub", launches: filepath.Join(t.TempDir(), "launches")}
	writeProviderDescriptor(t, h, f.provider, fmt.Sprintf(restartStubDescriptorYAML, f.provider, f.launches, kit.FakeCLIPath(t)))
	f.imported = importWritableWorkspace(t, h)
	f.chatID, f.runnerID = createStubChat(t, h, f.imported, f.provider)
	require.Eventually(t, f.launchedTimes(1), 10*time.Second, 5*time.Millisecond)
	return f
}

func (f restartFixture) launchCount(t *testing.T) int {
	t.Helper()
	n, err := f.launched()
	require.NoError(t, err)
	return n
}

func (f restartFixture) launched() (int, error) {
	raw, err := os.ReadFile(f.launches)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	return strings.Count(string(raw), "launched"), err
}

func (f restartFixture) launchedTimes(n int) func() bool {
	return func() bool {
		got, err := f.launched()
		return err == nil && got == n
	}
}

func (f restartFixture) hook(t *testing.T, event, payload string) {
	t.Helper()
	postHook(t, f.h, repoBase(f.imported), f.provider, f.runnerID, event, payload)
}

func (f restartFixture) submit(t *testing.T, text, requestID string, want int) {
	t.Helper()
	f.submitBody(t, map[string]string{"text": text, "clientRequestId": requestID}, want)
}

func (f restartFixture) submitBody(t *testing.T, body map[string]string, want int) {
	t.Helper()
	_ = f.h.raw(http.MethodPost, repoBase(f.imported)+"/chats/"+f.chatID+"/prompts", body, want).Body.Close()
}

func (f restartFixture) liveRunner(t *testing.T) string {
	t.Helper()
	f.h.Quiesce()
	return getAgentChat(t, f.h, repoBase(f.imported), f.chatID).LiveRunnerID
}

func TestRegression_TheCompactionCommandIsSettledByItsOwnCompaction(t *testing.T) {
	for _, command := range []string{"/shrink", "/shrink keep the tests"} {
		t.Run(command, func(t *testing.T) {
			f := newRestartFixture(t)
			f.hook(t, "session_start", `{"session_id":"sid-1"}`)
			requestID := uuid.NewString()
			f.submit(t, command, requestID, http.StatusOK)
			require.Eventually(t, f.launchedTimes(2), 10*time.Second, 5*time.Millisecond)
			f.runnerID = f.liveRunner(t)

			f.hook(t, "compact_pre", `{"session_id":"sid-1","trigger":"manual"}`)

			assert.Equal(t, []ledger.PromptSettled{{RequestID: requestID, Consumed: true, Reason: ledger.ReasonProviderBuiltin}},
				settledAs(t, chatRows(t, f.h, f.chatID), requestID))
		})
	}
}

func TestRegression_CommandSentMidTurnIsRefused(t *testing.T) {
	f := newRestartFixture(t)
	f.hook(t, "session_start", `{"session_id":"sid-1"}`)
	f.hook(t, "user_prompt", `{"prompt":"first"}`)

	f.submit(t, "/compact", uuid.NewString(), http.StatusConflict)

	assert.Equal(t, 1, f.launchCount(t))
}

func TestRegression_PromptSentWhileIdleStillRestartsTheCLI(t *testing.T) {
	f := newRestartFixture(t)
	f.hook(t, "session_start", `{"session_id":"sid-1"}`)

	f.submit(t, "hello", uuid.NewString(), http.StatusOK)

	require.Eventually(t, f.launchedTimes(2), 10*time.Second, 5*time.Millisecond)
}
