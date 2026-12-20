package sender_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	corepaths "github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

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
	w.Append(t, ledger.KindSessionBound, "", session.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: runner.CauseAssigned,
	})
	w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := prompt.EndTurn(w.State(t), prompt.TurnStatusDone, "")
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
	require.ErrorIs(t, err, submission.ErrUnsupported)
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

	require.ErrorIs(t, err, submission.ErrUnsupported)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendWithAProviderThatCannotResumeIsUnsupported(t *testing.T) {
	w := world.New(t, "claude")
	w.Agents.ByProvider["claude"].Session.Resume = nil
	w.Append(t, ledger.KindSessionBound, "", session.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: runner.CauseAssigned,
	})
	w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := prompt.EndTurn(w.State(t), prompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, submission.ErrUnsupported)
}

func TestSendWithAnUnresolvableProviderFails(t *testing.T) {
	w := world.New(t, "claude")
	boom := assert.AnError
	w.Agents.Err = boom

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, boom)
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
