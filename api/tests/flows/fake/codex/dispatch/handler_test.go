package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func TestHandlerRefusesAPayloadOfAnotherKind(t *testing.T) {
	tests := []struct {
		name string
		step sequence.Step
	}{
		{name: "text with an echo payload", step: sequence.Step{Kind: contract.KindText, Action: &utter.Echo{}}},
		{name: "text without a payload", step: sequence.Step{Kind: contract.KindText}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.StartPlan(t, script.Script{Steps: []sequence.Step{tc.step}}, port.NewFileSessions(t.TempDir()))
			r.Begin()
			r.StartTurn("go")
			require.Error(t, r.WaitDone())
		})
	}
}
