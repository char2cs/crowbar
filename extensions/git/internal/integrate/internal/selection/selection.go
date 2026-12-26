package selection

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

const (
	stagedFailed    = "integrate: read staged files"
	untrackedFailed = "integrate: read untracked files"
	nul             = "\x00"
	deletedCode     = "D"
	renamedCode     = "R"
	copiedCode      = "C"
	unmergedCode    = "U"
	literalPathspec = ":(top,literal)"
	mergeFailed     = "integrate: look for a merge in progress"

	partOfAMergeRefusal = "A merge is in progress — commit all of its files together."
	onePathFields       = 2
	twoPathFields       = 3
)

func Split(
	git repo.Git,
	dir string,
	chosen []string,
	skipped []string,
) (
	adding []string,
	leaving []string,
	err error,
) {
	stdout, err := read(git, dir, stagedFailed, "diff", "--cached", "--name-status", "-M", "-z")
	if err != nil {
		return nil, nil, err
	}
	changes := parseStaged(stdout)
	leaving = leftOut(changes, setOf(chosen), setOf(skipped))
	if err = refusePartOfAMerge(git, dir, changes, leaving); err != nil {
		return nil, nil, err
	}
	adding, err = addable(git, dir, chosen, changes)
	if err != nil {
		return nil, nil, err
	}
	return literal(adding), literal(leaving), nil
}

func leftOut(
	changes []stagedChange,
	chosen pathSet,
	skipped pathSet,
) (
	leaving []string,
) {
	for _, change := range changes {
		leaving = append(leaving, change.leftOut(chosen, skipped)...)
	}
	return leaving
}

func refusePartOfAMerge(
	git repo.Git,
	dir string,
	changes []stagedChange,
	leaving []string,
) error {
	if len(leaving) == 0 {
		return nil
	}
	head, err := git.Run(dir, "rev-parse", "--quiet", "--verify", "MERGE_HEAD")
	if err != nil {
		return fmt.Errorf("%s: %w", mergeFailed, err)
	}
	unmerged := slices.ContainsFunc(changes, stagedChange.isUnmerged)
	if head.ExitCode == 0 || unmerged {
		return refuse.Error{Reason: partOfAMergeRefusal}
	}
	return nil
}

func addable(
	git repo.Git,
	dir string,
	chosen []string,
	changes []stagedChange,
) (
	adding []string,
	err error,
) {
	removals := make([]string, 0, len(changes))
	for _, change := range changes {
		removals = append(removals, change.removed)
	}
	gone := setOf(removals)
	if !slices.ContainsFunc(chosen, gone.has) {
		return chosen, nil
	}
	untracked, err := read(git, dir, untrackedFailed, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	written := setOf(strings.Split(untracked, nul))
	adding = slices.DeleteFunc(slices.Clone(chosen), func(path string) bool {
		return gone.has(path) && !written.has(path)
	})
	return adding, nil
}

func literal(paths []string) (specs []string) {
	for _, path := range paths {
		specs = append(specs, literalPathspec+path)
	}
	return specs
}

func read(
	git repo.Git,
	dir string,
	op string,
	args ...string,
) (
	stdout string,
	err error,
) {
	result, err := git.Run(dir, args...)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	if err = cli.RequireSuccess(op, result); err != nil {
		return "", err
	}
	return result.Stdout, nil
}

func parseStaged(stdout string) (changes []stagedChange) {
	fields := strings.Split(strings.TrimSuffix(stdout, nul), nul)
	for len(fields) > 1 {
		change, used := changeAt(fields)
		changes = append(changes, change)
		fields = fields[used:]
	}
	return changes
}

func changeAt(fields []string) (
	change stagedChange,
	used int,
) {
	code, path := fields[0], fields[1]
	if code == deletedCode {
		return stagedChange{removed: path}, onePathFields
	}
	if code == unmergedCode {
		return stagedChange{path: path, unmerged: true}, onePathFields
	}
	renamed := strings.HasPrefix(code, renamedCode)
	copied := strings.HasPrefix(code, copiedCode)
	if !renamed && !copied {
		return stagedChange{path: path}, onePathFields
	}
	change = stagedChange{path: fields[2]}
	if renamed {
		change.removed = path
	}
	return change, twoPathFields
}
