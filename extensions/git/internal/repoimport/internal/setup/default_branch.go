package setup

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

func defaultCandidates() []string {
	return []string{"main", "develop", "master"}
}

func DefaultBranch(
	repos store.Repos,
	repo string,
) string {
	for _, candidate := range defaultCandidates() {
		if repos.Verify(repo, candidate) {
			return candidate
		}
	}
	if ref, found := repos.HeadRef(repo); found && ref != "" {
		return lastSegment(ref)
	}
	return defaultCandidates()[0]
}

func lastSegment(ref string) string {
	return ref[strings.LastIndex(ref, "/")+1:]
}
