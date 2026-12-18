package branchimport

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/branch"
)

const (
	fallbackBranch = "main"
	originHeadRef  = "refs/remotes/origin/HEAD"
)

type defaults struct {
	git branch.Git
}

func NewDefaults(git branch.Git) branchimport.Defaults {
	return defaults{git: git}
}

func (d defaults) DefaultBranch(repo string) string {
	if branch := d.lastSegment(repo, "symbolic-ref", originHeadRef); branch != "" {
		return branch
	}
	for _, candidate := range []string{"main", "develop", "master"} {
		if d.verified(repo, candidate) {
			return candidate
		}
	}
	if branch := d.lastSegment(repo, "symbolic-ref", "HEAD"); branch != "" {
		return branch
	}
	return fallbackBranch
}

func (d defaults) verified(
	repo string,
	branch string,
) bool {
	result, err := d.git.Run(repo, "rev-parse", "--verify", branch)
	return err == nil && result.ExitCode == 0
}

func (d defaults) lastSegment(
	repo string,
	args ...string,
) string {
	result, err := d.git.Run(repo, args...)
	if err != nil || result.ExitCode != 0 {
		return ""
	}
	ref := strings.TrimSpace(result.Stdout)
	return ref[strings.LastIndex(ref, "/")+1:]
}
