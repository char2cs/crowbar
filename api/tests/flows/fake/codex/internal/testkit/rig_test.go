package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestRigTurn(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{name: "one text step", source: "steps: [{do: text, text: hi}]\n", want: []string{"turn/started", "item/started:userMessage", "item/completed:userMessage", "item/started:agentMessage", "item/agentMessage/delta", "item/completed:agentMessage", "turn/completed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := testkit.Start(t, tc.source)
			rig.Begin()
			require.NotEmpty(t, rig.Thread)
			trace := testkit.Trace(rig.Turn("go"))
			require.Contains(t, trace, "turn/completed")
			require.Subset(t, trace, []string{"item/completed:agentMessage"})
			require.NoError(t, rig.Finish())
		})
	}
}
