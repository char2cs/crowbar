package problem_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxmodels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefused(t *testing.T) {
	refusal := problem.New(problem.InvalidArgument, "no such level")
	broken := errors.New("disk I/O error")
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error"},
		{name: "a coded refusal", err: refusal, want: true},
		{name: "a wrapped refusal", err: fmt.Errorf("create: %w", refusal), want: true},
		{name: "a refusal that names its cause", err: &problem.Error{Code: problem.Unprocessable, Err: broken}, want: true},
		{name: "a missing aggregate", err: fmt.Errorf("get: %w", asynxmodels.ErrNotFound), want: true},
		{name: "a command that is not valid", err: fmt.Errorf("%w: %w", refusal, asynxmodels.ErrValidation), want: true},
		{name: "a missing provider", err: problem.New(problem.AgentNotStarted, "removed"), want: true},
		{name: "a plain error", err: broken},
		{name: "a refusal beside a broken store", err: errors.Join(refusal, broken)},
		{name: "a refusal the write pipeline hands on", err: fmt.Errorf("place: %w: %w", asynxmodels.ErrPipelineFailed, refusal), want: true},
		{name: "a write the pipeline could not make", err: fmt.Errorf("%w: %w", asynxmodels.ErrPipelineFailed, broken)},
		{name: "a write that lost a race", err: fmt.Errorf("%w: version conflict", asynxmodels.ErrPipelineFailed)},
		{name: "a missing file", err: fmt.Errorf("open: %w", fs.ErrNotExist)},
		{name: "a cancelled context", err: context.Canceled},
		{name: "a service that is not ready", err: problem.New(problem.Unavailable, "later")},
		{name: "an outcome nobody knows", err: problem.New(problem.RequestOutcomeUncertain, "unknown")},
		{name: "an internal problem", err: problem.New(problem.Internal, "boom")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.Refused(tc.err))
		})
	}
}

func TestRefused_LeavesTheErrorAsItWas(t *testing.T) {
	err := fmt.Errorf("place: %w: %w", asynxmodels.ErrPipelineFailed, problem.ErrNotFound)

	problem.Refused(err)

	require.ErrorIs(t, err, asynxmodels.ErrPipelineFailed)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
