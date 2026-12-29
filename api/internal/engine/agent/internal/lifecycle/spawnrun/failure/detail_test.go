package failure_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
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

func TestFailureBeforeLaunch_SaysTheAgentDidNotStart(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "an error chain stays in the log", err: errors.New("boom"), want: "The agent could not be started. The log has the details."},
		{name: "a refusal keeps its words", err: fmt.Errorf("x: %w", problem.New(problem.Conflict, "This folder is busy")), want: "This folder is busy"},
		{name: "a failed connection", err: &flow.ApiserveFailure{Cause: errors.New("dial")}, want: "The agent could not be started. The log has the details."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := failure.BeforeLaunch(tc.err)

			require.Equal(t, problem.Problem{Code: problem.AgentNotStarted, Message: tc.want}, problem.Of(err))
			require.ErrorContains(t, err, tc.err.Error())
		})
	}
}

func TestFailureBeforeLaunch_KeepsWhatAlreadySaysWhatHappened(t *testing.T) {
	neverStarted := flow.NewNotStarted(problem.FailedDependency, "Install it", errors.New("not found"))
	lost := fmt.Errorf("%w: %w", supplier.ErrSessionRefused, protocol.ErrApidriverSessionLost)
	for _, err := range []error{nil, neverStarted, lost, context.Canceled} {
		require.Equal(t, err, failure.BeforeLaunch(err))
	}
}
