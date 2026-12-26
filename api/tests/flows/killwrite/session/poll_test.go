package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"

	"github.com/stretchr/testify/require"
)

var errCheck = errors.New("check failed")

type pollStep struct {
	done bool
	err  error
}

func TestUntil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		steps []pollStep
		want  error
		calls int
	}{
		{name: "done at once", steps: []pollStep{{done: true}}, calls: 1},
		{name: "done on the second check", steps: []pollStep{{}, {done: true}}, calls: 2},
		{name: "error stops the wait", steps: []pollStep{{err: errCheck}}, want: errCheck, calls: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			err := session.Until(t.Context(), scripted(tc.steps, &calls))
			require.ErrorIs(t, err, tc.want)
			require.Equal(t, tc.calls, calls)
		})
	}
}

func scripted(
	steps []pollStep,
	calls *int,
) func(context.Context) (bool, error) {
	return func(
		context.Context,
	) (
		bool,
		error,
	) {
		*calls++
		return steps[*calls-1].done, steps[*calls-1].err
	}
}
