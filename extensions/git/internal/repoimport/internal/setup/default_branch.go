package setup

import (
	"strings"
)

func defaultCandidates() []string {
	return []string{"main", "develop", "master"}
}

func (s *Session) DefaultBranch(repo string) string {
	for _, candidate := range defaultCandidates() {
		if s.Deps.Repos.Verify(repo, candidate) {
			return candidate
		}
	}
	if ref, found := s.Deps.Repos.HeadRef(repo); found && ref != "" {
		return lastSegment(ref)
	}
	return defaultCandidates()[0]
}

func lastSegment(ref string) string {
	return ref[strings.LastIndex(ref, "/")+1:]
}
