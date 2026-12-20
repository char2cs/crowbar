package session

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func TestActionOf(t *testing.T) {
	tests := []struct {
		name string
		step sequence.Step
		want disrupt.Sleep
	}{
		{name: "matching action", step: sequence.Step{Kind: contract.KindSleep, Action: &disrupt.Sleep{MS: 5}}, want: disrupt.Sleep{MS: 5}},
		{name: "other action", step: sequence.Step{Kind: contract.KindText, Action: &utter.Text{Text: "x"}}},
		{name: "no action", step: sequence.Step{Kind: contract.KindHang}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, actionOf[disrupt.Sleep](tc.step))
		})
	}
}

func TestTurnPlaysEveryStepKindTheScriptFormatKnows(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
	current := &turn{session: h.session}
	kinds := []contract.Kind{
		contract.KindText, contract.KindEcho, contract.KindReason, contract.KindSleep, contract.KindHang, contract.KindGarbage,
		contract.KindPost, contract.KindTool, contract.KindAsk, contract.KindElicit, contract.KindSubagent, contract.KindPlan,
		contract.KindPlanStep, contract.KindTelemetry, contract.KindDiff, contract.KindCompact, contract.KindRepeat,
		contract.KindSlowExit, contract.KindLoseSession, contract.KindStop, contract.KindFail, contract.KindScreen,
		contract.KindExit, contract.KindMCP, contract.KindDraft, contract.KindJoin, contract.KindIgnore, contract.KindQuitStop, contract.KindRetry,
	}
	for _, kind := range kinds {
		require.Contains(t, current.handlers(), kind)
	}
}

func TestTurnRejectsAStepKindItDoesNotPlay(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
	current := &turn{session: h.session}
	err := current.run(context.Background(), sequence.Step{Kind: "nonsense"}, payload.Scope{})
	require.ErrorIs(t, err, contract.ErrUnknownKind)
}

func TestTurnPlayStopsOnceTheTurnEnded(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: stop}\n  - {do: sleep, ms: 9}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Empty(t, h.sleeper.Slept)
}
