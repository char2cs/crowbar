package apply

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func noApply(
	context.Context,
	step.Env,
	*savepoint.Checkpoints,
) (
	tally.Counts,
	error,
) {
	return nil, nil
}

func noVerify(
	context.Context,
	step.Env,
) error {
	return nil
}

func TestImpls_Implements(t *testing.T) {
	impls := Impls{1: {Apply: noApply}, 2: {Verify: noVerify}}

	tests := []struct {
		name   string
		number int
		want   bool
	}{
		{name: "a step with an Apply", number: 1, want: true},
		{name: "a step with only a Verify", number: 2},
		{name: "a step without an implementation", number: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, impls.Implements(tc.number))
		})
	}
}
