package selection_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
)

func TestASkippedPathIsMatchedWhole(t *testing.T) {
	git := scriptedGit{staged: staged("M", "a", "M", "ab")}
	_, leaving, err := selection.Split(git, "/r", nil, []string{"ab"})
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if want := []string{spec("ab")}; !slices.Equal(leaving, want) {
		t.Fatalf("leaving %q, want %q", leaving, want)
	}
}

func (fed scriptedGit) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	cli.Result,
	error,
) {
	return fed.Run(dir, args...)
}
