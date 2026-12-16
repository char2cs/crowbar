package internal

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestObserveSteps(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		hook  bool
		apply error
		facts []string
	}{
		{name: "applied step is observed", hook: true, facts: []string{"migrate step 7"}},
		{name: "failed step is not observed", hook: true, apply: errBoom},
		{name: "no hook leaves the step alone", hook: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var facts []string
			var hook func(string)
			if tc.hook {
				hook = func(fact string) { facts = append(facts, fact) }
			}
			impls := migrate.Impls{7: {Apply: func(context.Context, migrate.Env, *migrate.Checkpoints) (migrate.Counts, error) {
				return nil, tc.apply
			}}}

			observed := observeSteps(hook, impls)
			_, err := observed[7].Apply(t.Context(), migrate.Env{}, nil)

			require.ErrorIs(t, err, tc.apply)
			assert.Equal(t, tc.facts, facts)
		})
	}
}
