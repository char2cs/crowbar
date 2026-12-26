package migrate

import (
	"context"
	"errors"
	"testing"

	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratesavepoint "github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObserve(t *testing.T) {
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

			observed := Observe(recorder(&facts), stepImpls(tc.apply))
			_, err := observed[7].Apply(t.Context(), migratestep.Env{}, nil)

			require.ErrorIs(t, err, tc.apply)
			assert.Equal(t, tc.facts, facts)
		})
	}
}

func TestObserveWithoutAHookLeavesTheStepAlone(t *testing.T) {
	impls := stepImpls(nil)

	observed := Observe(nil, impls)

	_, err := observed[7].Apply(t.Context(), migratestep.Env{}, nil)
	require.NoError(t, err)
}

func stepImpls(
	apply error,
) migrateapply.Routines {
	return migrateapply.Routines{7: {Apply: func(
		context.Context,
		migratestep.Env,
		*migratesavepoint.Checkpoints,
	) (
		migratetally.Counts,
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
