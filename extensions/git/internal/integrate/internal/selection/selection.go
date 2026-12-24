package selection

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

const (
	stagedFailed    = "integrate: read staged files"
	untrackedFailed = "integrate: read untracked files"
	nul             = "\x00"
	deletedCode     = "D"
	renamedCode     = "R"
	copiedCode      = "C"
	onePathFields   = 2
	twoPathFields   = 3
)

func Split(
	git repo.Git,
	dir string,
	chosen []string,
) (
	adding []string,
	leaving []string,
	err error,
) {
	staged, err := read(git, dir, stagedFailed, "diff", "--cached", "--name-status", "-M", "-z")
	if err != nil {
		return nil, nil, err
	}
	gone, leaving := sortOut(parseStaged(staged), chosen)
	if len(gone) == 0 {
		return chosen, leaving, nil
	}
	untracked, err := read(git, dir, untrackedFailed, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, nil, err
	}
	written := strings.Split(untracked, nul)
	adding = slices.DeleteFunc(slices.Clone(chosen), func(path string) bool {
		return slices.Contains(gone, path) && !slices.Contains(written, path)
	})
	return adding, leaving, nil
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

func sortOut(
	changes []stagedChange,
	chosen []string,
) (
	gone []string,
	leaving []string,
) {
	wanted := make(map[string]bool, len(chosen))
	for _, path := range chosen {
		wanted[path] = true
	}
	for _, change := range changes {
		if !wanted[change.name()] {
			leaving = append(leaving, change.paths()...)
			continue
		}
		if change.removed != "" {
			gone = append(gone, change.removed)
		}
	}
	return gone, leaving
}
