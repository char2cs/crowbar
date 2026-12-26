package branchimport

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/env"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/branch"
)

const (
	fallbackBranch = "main"
	originHeadRef  = "refs/remotes/origin/HEAD"
)

type defaults struct {
	git branch.Git
}

func NewDefaults(git branch.Git) env.Defaults {
	return defaults{git: git}
}

func (d defaults) DefaultBranch(repo string) string {
	if name := d.lastSegment(repo, "symbolic-ref", originHeadRef); name != "" {
		return name
	}
	for _, candidate := range []string{"main", "develop", "master"} {
		if d.verified(repo, candidate) {
			return candidate
		}
	}
	if name := d.lastSegment(repo, "symbolic-ref", "HEAD"); name != "" {
		return name
	}
	return fallbackBranch
}

func (d defaults) verified(
	repo string,
	name string,
) bool {
	result, err := d.git.Run(repo, "rev-parse", "--verify", name)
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
