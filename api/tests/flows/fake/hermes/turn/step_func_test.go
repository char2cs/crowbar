package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
)

func TestAStepWithTheWrongActionFailsTheTurnAndFreesTheSession(t *testing.T) {
	mismatched := script.Script{Steps: []sequence.Step{{Kind: stepkind.KindText, Action: &disrupt.Sleep{}}}}
	r := testkit.NewRigFor(t, mismatched)
	session := r.Client.Create()
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))

	require.Eventually(t, func() bool {
		return testkit.ErrorOf(r.Client.Submit(session, "again")) == nil
	}, testkit.Wait, testkit.Wait/100)
}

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
			_, events := testkit.RunScript(t, "steps:\n"+tc.source+"  - do: text\n    text: after\n", "go")

			require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, testkit.Kinds(events))
		})
	}
}
