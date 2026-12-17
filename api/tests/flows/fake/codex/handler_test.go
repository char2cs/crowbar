package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestHandlerRefusesAPayloadOfAnotherKind(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
	}{
		{name: "text with an echo payload", step: script.Step{Kind: script.KindText, Action: &script.Echo{}}},
		{name: "text without a payload", step: script.Step{Kind: script.KindText}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := startPlan(t, script.Script{Steps: []script.Step{tc.step}}, codex.NewFileSessions(t.TempDir()))
			r.begin()
			r.startTurn("go")
			require.Error(t, r.waitDone())
		})
	}
}
