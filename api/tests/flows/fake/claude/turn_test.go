package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestActionOf(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
		want script.Sleep
	}{
		{name: "matching action", step: script.Step{Kind: script.KindSleep, Action: &script.Sleep{MS: 5}}, want: script.Sleep{MS: 5}},
		{name: "other action", step: script.Step{Kind: script.KindText, Action: &script.Text{Text: "x"}}},
		{name: "no action", step: script.Step{Kind: script.KindHang}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, actionOf[script.Sleep](tc.step))
		})
	}
}

func TestTurnPlaysEveryStepKindTheScriptFormatKnows(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
	current := &turn{session: h.session}
	kinds := []script.Kind{
		script.KindText, script.KindEcho, script.KindReason, script.KindSleep, script.KindHang, script.KindGarbage,
		script.KindPost, script.KindTool, script.KindAsk, script.KindElicit, script.KindSubagent, script.KindPlan,
		script.KindPlanStep, script.KindTelemetry, script.KindDiff, script.KindCompact, script.KindRepeat,
		script.KindSlowExit, script.KindLoseSession, script.KindStop, script.KindFail, script.KindScreen,
		script.KindExit, script.KindMCP, script.KindReceipt, script.KindRefuse, script.KindDraft, script.KindJoin, script.KindIgnore,
	}
	for _, kind := range kinds {
		require.Contains(t, current.handlers(), kind)
	}
}

func TestTurnRejectsAStepKindItDoesNotPlay(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
	current := &turn{session: h.session}
	err := current.run(context.Background(), script.Step{Kind: "nonsense"}, Scope{})
	require.ErrorIs(t, err, script.ErrUnknownKind)
}

func TestTurnPlayStopsOnceTheTurnEnded(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: stop}\n  - {do: sleep, ms: 9}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Empty(t, h.sleeper.slept)
}
