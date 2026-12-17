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
		apply error
		facts []string
	}{
		{name: "applied step is observed", facts: []string{"migrate step 7"}},
		{name: "failed step is not observed", apply: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var facts []string

			observed := observeSteps(recorder(&facts), stepImpls(tc.apply))
			_, err := observed[7].Apply(t.Context(), migrate.Env{}, nil)

			require.ErrorIs(t, err, tc.apply)
			assert.Equal(t, tc.facts, facts)
		})
	}
}

func TestObserveStepsWithoutAHookLeavesTheStepAlone(t *testing.T) {
	impls := stepImpls(nil)

	observed := observeSteps(nil, impls)

	_, err := observed[7].Apply(t.Context(), migrate.Env{}, nil)
	require.NoError(t, err)
}

func stepImpls(
	apply error,
) migrate.Impls {
	return migrate.Impls{7: {Apply: func(
		context.Context,
		migrate.Env,
		*migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return nil, apply
	}}}
}

func recorder(
	facts *[]string,
) func(string) {
	return func(fact string) { *facts = append(*facts, fact) }
}
