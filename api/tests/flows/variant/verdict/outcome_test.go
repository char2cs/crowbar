package verdict_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/executor"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestOutcomeStatusFollowsTheExecutorError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want verdict.Status
	}{
		{name: "nil passes", want: verdict.StatusPassed},
		{name: "skip sentinel skips", err: verdict.ErrSkipped, want: verdict.StatusSkipped},
		{name: "wrapped skip skips", err: variantWrapped(verdict.ErrSkipped), want: verdict.StatusSkipped},
		{name: "anything else fails", err: boom.Err, want: verdict.StatusFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exec := &executor.Scripted{Results: map[string]error{"UF-A-01": tc.err}}
			outcomes := variant.NewRunner(1, exec).Run(context.Background(), []verdict.Job{{Case: verdict.Case{ID: "UF-A-01"}}})
			require.Equal(t, tc.want, outcomes[0].Status)
		})
	}
}

func variantWrapped(
	err error,
) error {
	return wrapError{cause: err}
}

type wrapError struct {
	cause error
}

func (e wrapError) Error() string {
	return "wrapped: " + e.cause.Error()
}

func (e wrapError) Unwrap() error {
	return e.cause
}
