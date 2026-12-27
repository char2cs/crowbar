package selection

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

const (
	mergeFailed         = "integrate: look for a merge in progress"
	partOfAMergeRefusal = "A merge is in progress — commit all of its files together."
)

func Leaving(
	git repo.Git,
	dir string,
	skipped []string,
) (
	leaving []string,
	err error,
) {
	if len(skipped) == 0 {
		return nil, nil
	}
	staged, err := within(git, dir, setOf(skipped), stagedFailed, "diff", "--cached", "--no-renames", "--name-only", "-z")
	if err != nil {
		return nil, err
	}
	for _, path := range skipped {
		if staged.has(path) {
			leaving = append(leaving, path)
		}
	}
	if len(leaving) == 0 {
		return nil, nil
	}
	return leaving, refusePartOfAMerge(git, dir)
}

func refusePartOfAMerge(
	git repo.Git,
	dir string,
) error {
	head, err := git.Run(dir, "rev-parse", "--quiet", "--verify", "MERGE_HEAD")
	if err != nil {
		return fmt.Errorf("%s: %w", mergeFailed, err)
	}
	merged, err := git.Run(dir, "diff", "--cached", "--diff-filter=U", "--quiet")
	if err != nil {
		return fmt.Errorf("%s: %w", mergeFailed, err)
	}
	if head.ExitCode == 0 || merged.ExitCode != 0 {
		return refuse.Error{Reason: partOfAMergeRefusal}
	}
	return nil
}
