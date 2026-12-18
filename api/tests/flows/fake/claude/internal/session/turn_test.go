package session

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func TestActionOf(t *testing.T) {
	tests := []struct {
		name string
		step sequence.Step
		want disrupt.Sleep
	}{
		{name: "matching action", step: sequence.Step{Kind: stepkind.KindSleep, Action: &disrupt.Sleep{MS: 5}}, want: disrupt.Sleep{MS: 5}},
		{name: "other action", step: sequence.Step{Kind: stepkind.KindText, Action: &utter.Text{Text: "x"}}},
		{name: "no action", step: sequence.Step{Kind: stepkind.KindHang}},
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
	kinds := []stepkind.Kind{
		stepkind.KindText, stepkind.KindEcho, stepkind.KindReason, stepkind.KindSleep, stepkind.KindHang, stepkind.KindGarbage,
		stepkind.KindPost, stepkind.KindTool, stepkind.KindAsk, stepkind.KindElicit, stepkind.KindSubagent, stepkind.KindPlan,
		stepkind.KindPlanStep, stepkind.KindTelemetry, stepkind.KindDiff, stepkind.KindCompact, stepkind.KindRepeat,
		stepkind.KindSlowExit, stepkind.KindLoseSession, stepkind.KindStop, stepkind.KindFail, stepkind.KindScreen,
		stepkind.KindExit, stepkind.KindMCP, stepkind.KindDraft, stepkind.KindJoin, stepkind.KindIgnore, stepkind.KindQuitStop, stepkind.KindRetry,
	}
	for _, kind := range kinds {
		require.Contains(t, current.handlers(), kind)
	}
}

func TestTurnRejectsAStepKindItDoesNotPlay(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
	current := &turn{session: h.session}
	err := current.run(context.Background(), sequence.Step{Kind: "nonsense"}, payload.Scope{})
	require.ErrorIs(t, err, stepkind.ErrUnknownKind)
}

func TestTurnPlayStopsOnceTheTurnEnded(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: stop}\n  - {do: sleep, ms: 9}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Empty(t, h.sleeper.Slept)
}
