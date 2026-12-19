package send_test

import (
	"os"
	"path/filepath"
	"testing"

	corepaths "github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendRestartsTheProviderWithTheCarrier(t *testing.T) {
	w := world.New(t, "claude")
	w.Screens.State = terminal.ScreenState{Text: "draft", BracketedPaste: true}

	got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	in := w.Spawner.Inputs[0]
	assert.Equal(t, got.RunnerID, in.RunnerID)
	assert.Equal(t, "pty-2", got.TerminalSessionID)
	assert.Equal(t, "hello", in.PromptMessage)
	assert.Equal(t, "earlier talk", in.Conversation)
	assert.NotEmpty(t, in.FinalSteps)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Marked)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Quitted)
	recorded := w.Pending(t)
	assert.Equal(t, ledger.DeliveryRestart, recorded.Delivery)
	assert.Equal(t, got.RunnerID, recorded.RunnerID)
}

func TestSendIsAssignedAFreshSessionWhenTheProviderPinsOne(t *testing.T) {
	w := world.New(t, "claude")
	w.Screens.State = terminal.ScreenState{Text: "draft", BracketedPaste: true}

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	launch := w.Spawner.Inputs[0].Launch
	require.NotNil(t, launch)
	assert.NotNil(t, launch.Assign)
	assert.Empty(t, launch.ResumeID)
}

func TestSendResumesTheBoundSessionOnceItHasTurned(t *testing.T) {
	w := world.New(t, "claude")
	w.Screens.State = terminal.ScreenState{Text: "draft", BracketedPaste: true}
	w.Append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.State(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	in := w.Spawner.Inputs[0]
	assert.Equal(t, "s-1", in.Launch.ResumeID)
	assert.True(t, in.Resuming)
}

func TestSendPushesOverAnOpenAPIConnection(t *testing.T) {
	cases := []struct {
		name     string
		provider string
	}{
		{"a provider that also types", "codex"},
		{"an api only provider", "hermes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, tc.provider)
			w.API.Links[world.RunnerOne] = true
			w.IdleComposer(t)

			got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, []map[string]string{{"session_id": "", "cwd": "/work", "text": "hello"}}, w.API.Pushed)
			assert.Equal(t, world.RunnerOne, got.RunnerID)
			assert.Empty(t, w.Term.Writes)
			assert.Empty(t, w.Spawner.Inputs)
			assert.Equal(t, ledger.DeliveryAPI, w.Pending(t).Delivery)
		})
	}
}

func TestSendPushesTheBoundSession(t *testing.T) {
	w := world.New(t, "codex")
	w.API.Links[world.RunnerOne] = true
	w.Append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "codex", SessionID: "s-9", Cause: ledger.CauseAssigned,
	})

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.API.Pushed, 1)
	assert.Equal(t, "s-9", w.API.Pushed[0]["session_id"])
}

func TestSendPushFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
		lost   int
	}{
		{"a lost world.Session", protocol.ErrApidriverSessionLost, refusal.ErrSessionLost, ledger.ReasonSessionLost, 1},
		{"an unknown failure", assert.AnError, refusal.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "codex")
			w.API.Links[world.RunnerOne] = true
			w.API.Err = tc.err

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.Pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
			assert.Len(t, w.Losses.Lost, tc.lost)
		})
	}
}

func TestSendRestartsInsteadOfPushingWhenTheSelectionNeedsARestart(t *testing.T) {
	w := world.New(t, "claude")
	w.API.Links[world.RunnerOne] = true
	record := w.Records.Rows[world.ThreadID]
	record.Model = "opus"
	w.Records.Rows[world.ThreadID] = record

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Empty(t, w.API.Pushed)
	assert.Len(t, w.Spawner.Inputs, 1)
}

func stored(
	t *testing.T,
	w *world.World,
	name string,
) string {
	t.Helper()
	dir := corepaths.AttachmentsDir(w.Home, world.ThreadID)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	return filepath.ToSlash(path)
}

func TestSendTypedReferencesTheStoredAttachmentFileButRecordsTheLogicalText(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)
	path := stored(t, w, "a.png")
	text := "see [a](chats/" + world.ThreadID + "/attachments/a.png) now"

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, text, world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~see [a](" + path + ") now\x1b[201~\r"}, w.Term.Writes)
	recorded := w.Pending(t)
	assert.Equal(t, text, recorded.Text)
	assert.Equal(t, "see [a]("+path+") now", recorded.Dispatch)
}

func TestSendLeavesReferencesAloneThatAreNotThisThreadsStoredFiles(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"another thread", "[a](chats/other/attachments/a.png)"},
		{"a missing file", "[a](chats/" + world.ThreadID + "/attachments/missing.png)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)
			stored(t, w, "a.png")

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, tc.text, world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, []string{"\x1b[200~" + tc.text + "\x1b[201~\r"}, w.Term.Writes)
			assert.Empty(t, w.Pending(t).Dispatch)
		})
	}
}

func TestSendPushesTheStoredAttachmentFileOverAPI(t *testing.T) {
	w := world.New(t, "codex")
	w.API.Links[world.RunnerOne] = true
	path := stored(t, w, "a.png")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "[a](chats/"+world.ThreadID+"/attachments/a.png) twice [a](chats/"+world.ThreadID+"/attachments/a.png)", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.API.Pushed, 1)
	assert.Equal(t, "["+"a]("+path+") twice [a]("+path+")", w.API.Pushed[0]["text"])
}

func TestSendRestartFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"the provider refuses the world.Session", refusal.ErrSpawnRefused, refusal.ErrSessionLost, ledger.ReasonSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, refusal.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Spawner.Err = tc.err

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.Pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}

func TestSendRestartWithAReplacementThatHasNoDeliveryIdentityIsUncertain(t *testing.T) {
	w := world.New(t, "claude")
	w.Spawner.Session = ""

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrOutcomeUnknown)
	assert.Equal(t, ledger.PromptStatusSettled, w.Pending(t).Status)
}

func TestSendRestartWithAReplacementOverAPIIsDelivered(t *testing.T) {
	w := world.New(t, "claude")
	w.Spawner.Session = ""
	w.Spawner.ViaAPI = true

	got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.NotEmpty(t, got.RunnerID)
	assert.Empty(t, got.TerminalSessionID)
}

func TestSendRestartMarksTheOutgoingRunnerAndQuitsItBeforeSpawning(t *testing.T) {
	w := world.New(t, "claude")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Marked)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Quitted)
	_, outgoing := w.Live.ByRunner(world.RunnerOne)
	assert.False(t, outgoing)
}

func TestSendRestartIsBusyWhenARunnerRetakesTheThreadWhileTheOutgoingOneQuits(t *testing.T) {
	w := world.New(t, "claude")
	w.Displacer.Keep = true

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrBusy)
	assert.Empty(t, w.Spawner.Inputs)
	assert.Equal(t, ledger.PromptStatusSettled, w.Pending(t).Status)
}

func TestSendRestartsOnlyWhereTheProviderDeclaresTheRestartStrategyOrTheSelectionChanged(t *testing.T) {
	cases := []struct {
		name     string
		strategy string
		model    string
		check    func(*testing.T, *world.World, error)
	}{
		{"restart strategy", "restart_tui", "", assertRestarted},
		{"another strategy and no change", "hotswap", "", assertUnsupported},
		{"another strategy and a changed model", "hotswap", "opus", assertRestarted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Strategy = tc.strategy
			record := w.Records.Rows[world.ThreadID]
			record.Model = tc.model
			w.Records.Rows[world.ThreadID] = record

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			tc.check(t, w, err)
		})
	}
}

func assertRestarted(
	t *testing.T,
	w *world.World,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.Spawner.Inputs, 1)
}

func assertUnsupported(
	t *testing.T,
	w *world.World,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, refusal.ErrUnsupported)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendWithAnApiOnlyProviderCarriesNoPromptSteps(t *testing.T) {
	w := world.New(t, "hermes")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	assert.Empty(t, w.Spawner.Inputs[0].FinalSteps)
}

func TestSendWithAProviderThatCannotSubmitPromptsIsUnsupported(t *testing.T) {
	w := world.New(t, "claude")
	w.Agents.ByProvider["claude"].Presentation.PromptSubmit = nil

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrUnsupported)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendWithAProviderThatCannotResumeIsUnsupported(t *testing.T) {
	w := world.New(t, "claude")
	w.Agents.ByProvider["claude"].Session.Resume = nil
	w.Append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.State(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrUnsupported)
}

func TestSendWithAnUnresolvableProviderFails(t *testing.T) {
	w := world.New(t, "claude")
	boom := assert.AnError
	w.Agents.Err = boom

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, boom)
}
