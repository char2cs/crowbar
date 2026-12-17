package git_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/git"
)

func BenchmarkMergeCommit(b *testing.B) {
	dir := initRepo(b)
	makeCommit(b, dir, "base.txt", "base\n", "base")
	e := git.New()

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		b.StopTimer()
		name := fmt.Sprintf("feature-%d", i)
		gitRun(b, dir, "checkout", "-b", name, "main")
		makeCommit(b, dir, name+".txt", "x\n", name)
		gitRun(b, dir, "checkout", "main")
		b.StartTimer()
		require.NoError(b, e.MergeCommit(b.Context(), dir, name))
	}
}
