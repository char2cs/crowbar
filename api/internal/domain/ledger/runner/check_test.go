package runner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		kind row.Kind
		body any
		ok   bool
	}{
		{"a started runner", row.KindRunnerStarted, runner.Started{RunnerID: "r1", Provider: "claude"}, true},
		{"a started runner without its id", row.KindRunnerStarted, runner.Started{Provider: "claude"}, false},
		{"a started runner without its provider", row.KindRunnerStarted, runner.Started{RunnerID: "r1"}, false},
		{"an exited runner", row.KindRunnerExited, runner.Exited{RunnerID: "r1", Reason: "done"}, true},
		{"an exited runner without its id", row.KindRunnerExited, runner.Exited{Reason: "done"}, false},
		{"an exited runner without a reason", row.KindRunnerExited, runner.Exited{RunnerID: "r1"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, "", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, runner.Check(entry) == nil)
		})
	}
}
