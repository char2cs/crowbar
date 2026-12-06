package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStepsTheWireCannotCarryAreSkipped(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "plan", source: "  - do: plan\n    steps:\n      - {text: a, status: pending}\n"},
		{name: "plan step", source: "  - do: plan-step\n    id: a\n"},
		{name: "diff", source: "  - do: diff\n    text: '--- a'\n"},
		{name: "compact", source: "  - do: compact\n"},
		{name: "screen", source: "  - do: screen\n    text: shown\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := runScript(t, "steps:\n"+tc.source+"  - do: text\n    text: after\n", "go")

			require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, kinds(events))
		})
	}
}
