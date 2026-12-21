package ask_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/activity"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func asked(
	t *testing.T,
	seq int64,
	a ledgerask.Ask,
) ledgerrow.Row {
	t.Helper()
	if a.Event == "" {
		a.Event = "permission"
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindAsk, "T1", "", a)
	require.NoError(t, err)
	r.Seq = seq
	return r
}

func resolution(
	t *testing.T,
	askID string,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindAskResolved, "T1", "", ledgerask.Resolved{AskID: askID, Resolution: ledgerask.ResolutionAnswered})
	require.NoError(t, err)
	return r
}

func book(
	t *testing.T,
	asks ...ledgerask.Ask,
) (b ledgerask.Book) {
	t.Helper()
	for i, a := range asks {
		b.Open(asked(t, int64(i+1), a))
	}
	return b
}

func TestAskBook_AnAskIsPendingUntilResolved(t *testing.T) {
	b := book(t,
		ledgerask.Ask{AskID: "a1", ToolID: "tool-1", ToolName: "Bash"},
		ledgerask.Ask{AskID: "a2", PromptID: "p2"},
	)

	pending := b.Pending()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"a1", "a2"}, []string{pending[0].AskID, pending[1].AskID}, "oldest first")
	assert.Equal(t, "T1", pending[0].TurnID)
	assert.Equal(t, []string{"a1"}, b.OfTool("", "tool-1"))
	got, ok := b.Get("a1")
	require.True(t, ok)
	assert.Equal(t, "Bash", got.ToolName)

	b.Resolve(resolution(t, "a1"))

	assert.Len(t, b.Pending(), 1)
	_, ok = b.Get("a1")
	assert.False(t, ok)
}

func TestAskBook_SameRecognisesARetriedDelivery(t *testing.T) {
	b := book(t,
		ledgerask.Ask{AskID: "tool", ToolID: "tool-1", ToolName: "Bash"},
		ledgerask.Ask{AskID: "prompt", PromptID: "p1", ToolName: "Read"},
		ledgerask.Ask{AskID: "bare", ToolName: "Edit", Question: "may I?"},
	)

	for name, tc := range map[string]struct {
		ask  ledgerask.Ask
		want string
	}{
		"by tool":                 {ledgerask.Ask{Event: "permission", ToolID: "tool-1"}, "tool"},
		"by prompt id & tool":     {ledgerask.Ask{Event: "permission", PromptID: "p1", ToolName: "Read"}, "prompt"},
		"by tool name & question": {ledgerask.Ask{Event: "permission", ToolName: "Edit", Question: "may I?"}, "bare"},
	} {
		t.Run(name, func(t *testing.T) {
			id, ok := b.Same("", tc.ask)
			require.True(t, ok)
			assert.Equal(t, tc.want, id)
		})
	}
	_, ok := b.Same("", ledgerask.Ask{Event: "elicitation", ToolID: "tool-1"})
	assert.False(t, ok, "another event is another ask")
	_, ok = b.Same("A", ledgerask.Ask{Event: "permission", ToolID: "tool-1"})
	assert.False(t, ok, "another scope is another ask")
	_, ok = b.Same("", ledgerask.Ask{Event: "permission", ToolID: "tool-2"})
	assert.False(t, ok)
	_, ok = b.Same("", ledgerask.Ask{Event: "permission", PromptID: "p1", ToolName: "Write"})
	assert.False(t, ok, "a turn's prompt id names every ask the turn raises: another tool is another ask")
}

func TestAskBook_AbandonDropsTheAsksItSelects(t *testing.T) {
	b := book(t, ledgerask.Ask{AskID: "keep"}, ledgerask.Ask{AskID: "drop", Answerable: true})

	b.Abandon(func(a ledgerask.Pending) bool { return a.Answerable })

	pending := b.Pending()
	require.Len(t, pending, 1)
	assert.Equal(t, "keep", pending[0].AskID)
}

func TestAskBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	b := book(t, ledgerask.Ask{AskID: "a1"})
	clone := b.Clone()

	b.Resolve(resolution(t, "a1"))

	assert.Len(t, clone.Pending(), 1)
}

func TestAskBook_ChoicesListsAsksWithNoResolution(t *testing.T) {
	options := []byte(`[{"id":"allow","kind":"allow_once","label":"Allow"}]`)
	b := book(t,
		ledgerask.Ask{
			AskID: "choice-1", Kind: activity.ChoiceKindPermission, ToolID: "tool-1", ToolName: "Bash",
			Question: "Run it?", Options: options,
		},
		ledgerask.Ask{AskID: "note", Event: "notification"},
		ledgerask.Ask{AskID: "choice-2", Kind: activity.ChoiceKindPermission, Options: []byte(`{"not":"a list"}`)},
		ledgerask.Ask{AskID: "choice-3", Kind: activity.ChoiceKindPermission},
	)
	b.Resolve(resolution(t, "choice-3"))

	got := b.Choices("c1")

	require.Len(t, got, 2, "an ask with no choice, and an answered one, are not open choices")
	assert.Equal(t, "choice-1", got[0].ID)
	assert.Equal(t, "c1", got[0].ChatID)
	assert.Equal(t, "T1", got[0].TurnID)
	assert.Equal(t, int64(1), got[0].Seq)
	assert.Equal(t, "tool-1", got[0].ToolID)
	assert.Equal(t, "Bash", got[0].ToolName)
	assert.Equal(t, "Run it?", got[0].Question)
	assert.Equal(t, []activity.ChoiceOption{{ID: "allow", Kind: "allow_once", Label: "Allow"}}, got[0].Options)
	assert.Equal(t, "choice-2", got[1].ID)
	assert.Empty(t, got[1].Options, "options that do not decode leave the question without them")
}
