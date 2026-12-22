package probe

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"
)

const (
	SmallThreads = 120
	BigThreads   = 10000
)

func Generate(
	t *testing.T,
	spec plan.Spec,
) (
	home string,
	counts plan.Counts,
) {
	t.Helper()
	home = t.TempDir()
	counts, err := corpus.Generate(t.Context(), home, spec)
	require.NoError(t, err)
	return home, counts
}

func Small(
	t *testing.T,
) (
	home string,
	counts plan.Counts,
) {
	t.Helper()
	return Generate(t, plan.Spec{Seed: 1, Threads: SmallThreads})
}
