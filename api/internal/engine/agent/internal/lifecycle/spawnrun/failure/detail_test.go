package failure_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
)

func TestFailureDetail(t *testing.T) {
	plain := errors.New("boom")
	tests := []struct {
		name string
		Err  error
		want string
	}{
		{name: "an error chain stays in the log", Err: fmt.Errorf("lifecycle: spawn runner: %w", plain), want: "The agent could not be started. The log has the details."},
		{name: "a refusal keeps its words", Err: fmt.Errorf("lifecycle: prepare: %w", problem.New(problem.Conflict, "This folder is busy")), want: "This folder is busy"},
		{name: "a failed connection", Err: &flow.ApiserveFailure{Cause: plain}, want: "The agent could not be started. The log has the details."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, failure.Detail(tc.Err))
		})
	}
}
