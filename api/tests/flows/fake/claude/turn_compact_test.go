package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnCompact(t *testing.T) {
	tests := []struct {
		name        string
		steps       string
		wantSleeps  []int
		wantTrigger string
	}{
		{
			name:        "defaults to a manual trigger and the default pause",
			steps:       "steps:\n  - {do: compact}\n",
			wantSleeps:  []int{600},
			wantTrigger: "manual",
		},
		{
			name:        "auto trigger with its own pause",
			steps:       "steps:\n  - {do: compact, trigger: auto, ms: 800}\n",
			wantSleeps:  []int{800},
			wantTrigger: "auto",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "PreCompact", "PostCompact", "Stop"}, h.events())
			require.Equal(t, tc.wantSleeps, h.sleeper.slept)
			require.Equal(t, tc.wantTrigger, h.named("PostCompact")[0]["trigger"])
			require.Contains(t, h.out.String(), "[compacting]")
		})
	}
}

func TestTurnCompactHoldNeverFinishes(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: compact, hold: true}\n", nil, "")
	require.ErrorIs(t, h.promptUntilHeld("go"), context.Canceled)
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "PreCompact"}, h.events())
}
