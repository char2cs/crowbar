package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func ask(
	t *testing.T,
	a transcript.Ask,
) transcript.Row {
	t.Helper()
	if a.Event == "" {
		a.Event = "permission"
	}
	return row(t, transcript.KindAsk, "T1", a)
}

func TestState_AnAskIsPendingUntilResolved(t *testing.T) {
	rows := sequenced(t,
		turnStart(t, "T1"),
		ask(t, transcript.Ask{AskID: "a1", ToolID: "tool-1", ToolName: "Bash"}),
		ask(t, transcript.Ask{AskID: "a2", PromptID: "p2"}),
	)
	st := transcript.Fold("c1", rows)

	pending := st.PendingAsks()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"a1", "a2"}, []string{pending[0].AskID, pending[1].AskID}, "oldest first")
	assert.Equal(t, "T1", pending[0].TurnID)
	assert.Equal(t, []string{"a1"}, st.AsksOfTool("", "tool-1"))

	resolved, err := transcript.ResolveAsk(st, "a1", transcript.ResolutionAnswered, []string{"allow"})
	require.NoError(t, err)
	require.Len(t, resolved, 1)
	resolved[0].Seq = 4
	st.Apply(resolved[0])
	assert.Len(t, st.PendingAsks(), 1)

	again, err := transcript.ResolveAsk(st, "a1", transcript.ResolutionAnswered, nil)
	require.NoError(t, err)
	assert.Empty(t, again, "a closed ask is closed once")
}

func TestState_SameAskRecognisesARetriedDelivery(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		ask(t, transcript.Ask{AskID: "tool", ToolID: "tool-1", ToolName: "Bash"}),
		ask(t, transcript.Ask{AskID: "prompt", PromptID: "p1", ToolName: "Read"}),
		ask(t, transcript.Ask{AskID: "bare", ToolName: "Edit", Question: "may I?"}),
	))

	for name, tc := range map[string]struct {
		ask  transcript.Ask
		want string
	}{
		"by tool":                 {transcript.Ask{Event: "permission", ToolID: "tool-1"}, "tool"},
		"by prompt id & tool":     {transcript.Ask{Event: "permission", PromptID: "p1", ToolName: "Read"}, "prompt"},
		"by tool name & question": {transcript.Ask{Event: "permission", ToolName: "Edit", Question: "may I?"}, "bare"},
	} {
		t.Run(name, func(t *testing.T) {
			id, ok := st.SameAsk("", tc.ask)
			require.True(t, ok)
			assert.Equal(t, tc.want, id)
		})
	}
	_, ok := st.SameAsk("", transcript.Ask{Event: "elicitation", ToolID: "tool-1"})
	assert.False(t, ok, "another event is another ask")
	_, ok = st.SameAsk("A", transcript.Ask{Event: "permission", ToolID: "tool-1"})
	assert.False(t, ok, "another scope is another ask")
	_, ok = st.SameAsk("", transcript.Ask{Event: "permission", ToolID: "tool-2"})
	assert.False(t, ok)
	_, ok = st.SameAsk("", transcript.Ask{Event: "permission", PromptID: "p1", ToolName: "Write"})
	assert.False(t, ok, "a turn's prompt id names every ask the turn raises: another tool is another ask")
}

func TestState_AsksDoNotOutliveTheirTurnOrTheirRunner(t *testing.T) {
	ends := map[string]transcript.Row{
		"its turn ended":  ended(t, "T1"),
		"its turn failed": row(t, transcript.KindTurnFailed, "T1", transcript.TurnFailed{Reason: "rate_limit"}),
		"its runner exited": row(t, transcript.KindRunnerExited, "",
			transcript.RunnerExited{RunnerID: "run-1", Reason: "exited"}),
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			st := transcript.Fold("c1", sequenced(t,
				turnStart(t, "T1"), ask(t, transcript.Ask{AskID: "a1", Answerable: true}), end,
			))
			assert.Empty(t, st.PendingAsks())
		})
	}
}

func TestState_AHeldAskOutlivesAnEndASubagentRunsPast(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", transcript.SubagentStart),
		ask(t, transcript.Ask{AskID: "held", Answerable: true}),
		ask(t, transcript.Ask{AskID: "unheld"}),
		scoped(t, transcript.KindAsk, "T1", "A", transcript.Ask{AskID: "held-in-A", Event: "permission", Answerable: true}),
		row(t, transcript.KindTurnEnded, "T1", transcript.TurnEnded{Status: "done", RunnerID: "run-1"}),
	))
	open := func() (ids []string) {
		for _, a := range st.PendingAsks() {
			ids = append(ids, a.AskID)
		}
		return ids
	}
	assert.Equal(t, []string{"held", "held-in-A"}, open(), "nothing holds the unheld one")

	stop := subagent(t, "A", transcript.SubagentStop)
	stop.Seq = 7
	st.Apply(stop)
	assert.Equal(t, []string{"held"}, open(), "A's ask closes with A")
}

func TestCheck_AnAskNeedsAnIDAndAnEventAndClosesAsAKnownResolution(t *testing.T) {
	require.NoError(t, transcript.Check(transcript.State{}, ask(t, transcript.Ask{AskID: "a"})))
	require.ErrorIs(t, transcript.Check(transcript.State{}, ask(t, transcript.Ask{})), transcript.ErrMalformedRow)
	resolved := row(t, transcript.KindAskResolved, "T1", transcript.AskResolved{AskID: "a", Resolution: "maybe"})
	require.ErrorIs(t, transcript.Check(transcript.State{}, resolved), transcript.ErrMalformedRow)
	for _, how := range []string{
		transcript.ResolutionAnswered, transcript.ResolutionProceeded, transcript.ResolutionRefused, transcript.ResolutionAbandoned,
	} {
		resolved := row(t, transcript.KindAskResolved, "T1", transcript.AskResolved{AskID: "a", Resolution: how})
		require.NoError(t, transcript.Check(transcript.State{}, resolved), how)
	}
}

func TestState_OpenAsksListsAsksWithNoResolution(t *testing.T) {
	options := []byte(`[{"id":"allow","kind":"allow_once","label":"Allow"}]`)
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		ask(t, transcript.Ask{
			AskID: "choice-1", Kind: domain.ChoiceKindPermission, ToolID: "tool-1", ToolName: "Bash",
			Question: "Run it?", Options: options,
		}),
		ask(t, transcript.Ask{AskID: "note", Event: "notification"}),
		ask(t, transcript.Ask{AskID: "choice-2", Kind: domain.ChoiceKindPermission, Options: []byte(`{"not":"a list"}`)}),
		ask(t, transcript.Ask{AskID: "choice-3", Kind: domain.ChoiceKindPermission}),
	))
	resolved, err := transcript.ResolveAsk(st, "choice-3", transcript.ResolutionAnswered, []string{"allow"})
	require.NoError(t, err)
	resolved[0].Seq = 6
	st.Apply(resolved[0])

	got := st.OpenAsks()

	require.Len(t, got, 2, "an ask with no choice, and an answered one, are not open choices")
	assert.Equal(t, "choice-1", got[0].ID)
	assert.Equal(t, "c1", got[0].ChatID)
	assert.Equal(t, "T1", got[0].TurnID)
	assert.Equal(t, int64(2), got[0].Seq)
	assert.Equal(t, "tool-1", got[0].ToolID)
	assert.Equal(t, "Bash", got[0].ToolName)
	assert.Equal(t, "Run it?", got[0].Question)
	assert.Equal(t, []domain.ActivityChoiceOption{{ID: "allow", Kind: "allow_once", Label: "Allow"}}, got[0].Options)
	assert.Equal(t, "choice-2", got[1].ID)
	assert.Empty(t, got[1].Options, "options that do not decode leave the question without them")
}
