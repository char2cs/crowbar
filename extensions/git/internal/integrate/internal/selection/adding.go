package selection

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

const (
	stagedFailed    = "integrate: read staged files"
	untrackedFailed = "integrate: read untracked files"
)

func Adding(
	git repo.Git,
	dir string,
	chosen []string,
) (
	adding []string,
	err error,
) {
	gone, err := within(git, dir, setOf(chosen), stagedFailed,
		"diff", "--cached", "--no-renames", "--diff-filter=D", "--name-only", "-z")
	if err != nil {
		return nil, err
	}
	if len(gone) == 0 {
		return chosen, nil
	}
	written, err := within(git, dir, gone, untrackedFailed, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(chosen), func(path string) bool {
		return gone.has(path) && !written.has(path)
	}), nil
}
