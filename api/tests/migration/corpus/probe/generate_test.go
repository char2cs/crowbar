package probe_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestGenerateWritesTheThreadsItWasAskedFor(t *testing.T) {
	t.Parallel()
	home, counts := probe.Generate(t, plan.Spec{Seed: 1, Threads: probe.SmallThreads})

	require.Equal(t, probe.SmallThreads, counts.Threads)
	require.FileExists(t, filepath.Join(home, "LAYOUT"))
}

func TestSmallIsSeedOneAtSmallThreads(t *testing.T) {
	t.Parallel()
	_, small := probe.Small(t)
	_, generated := probe.Generate(t, plan.Spec{Seed: 1, Threads: probe.SmallThreads})

	require.Equal(t, generated, small)
}
