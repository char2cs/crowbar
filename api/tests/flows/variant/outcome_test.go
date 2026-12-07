package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestOutcomeStatusFollowsTheExecutorError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want variant.Status
	}{
		{name: "nil passes", want: variant.StatusPassed},
		{name: "skip sentinel skips", err: variant.ErrSkipped, want: variant.StatusSkipped},
		{name: "wrapped skip skips", err: variantWrapped(variant.ErrSkipped), want: variant.StatusSkipped},
		{name: "anything else fails", err: errBoom, want: variant.StatusFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exec := &scriptedExecutor{results: map[string]error{"UF-A-01": tc.err}}
			outcomes := variant.NewRunner(1, exec).Run(context.Background(), []variant.Job{{Case: variant.Case{ID: "UF-A-01"}}})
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
