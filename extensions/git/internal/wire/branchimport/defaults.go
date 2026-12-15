package branchimport

import "strings"

const fallbackBranch = "main"

type defaults struct {
	git Git
}

func defaultCandidates() []string {
	return []string{"main", "develop", "master"}
}

func (d defaults) DefaultBranch(repo string) string {
	for _, candidate := range defaultCandidates() {
		if d.verified(repo, candidate) {
			return candidate
		}
	}
	if head := d.headBranch(repo); head != "" {
		return head
	}
	return fallbackBranch
}

func (d defaults) verified(
	repo string,
	branch string,
) bool {
	result, err := d.git.Run(repo, "rev-parse", "--verify", "--quiet", localRefPrefix+branch)
	return err == nil && result.ExitCode == 0
}

func (d defaults) headBranch(repo string) string {
	result, err := d.git.Run(repo, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || result.ExitCode != 0 {
		return ""
	}
	return strings.TrimSpace(result.Stdout)
}
