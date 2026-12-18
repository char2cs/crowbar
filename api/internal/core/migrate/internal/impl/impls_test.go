package impl

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/checkpoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func TestImpls_Implements(t *testing.T) {
	apply := func(context.Context, step.Env, *checkpoint.Checkpoints) (count.Counts, error) { return nil, nil }
	impls := Impls{1: {Apply: apply}, 2: {Verify: func(context.Context, step.Env) error { return nil }}}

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
