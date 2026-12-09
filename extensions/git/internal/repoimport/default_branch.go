package repoimport

import "strings"

func defaultCandidates() []string {
	return []string{"main", "develop", "master"}
}

func (s *Service) defaultBranch(repo string) string {
	for _, candidate := range defaultCandidates() {
		if s.deps.Repos.Verify(repo, candidate) {
			return candidate
		}
	}
	if ref, found := s.deps.Repos.HeadRef(repo); found && ref != "" {
		return lastSegment(ref)
	}
	return defaultCandidates()[0]
}

func lastSegment(ref string) string {
	return ref[strings.LastIndex(ref, "/")+1:]
}
