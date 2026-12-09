package branchimport

import "slices"

type nesting struct {
	base     map[string]string
	roster   roster
	created  map[string]string
	fallback string
}

func (n nesting) parentOf(branch string) string {
	parent := n.base[branch]
	if key, found := n.created[parent]; found {
		return key
	}
	if key, found := n.roster.byBranch[parent]; found {
		return key
	}
	return n.fallback
}

func (s *Service) nest(t target) (nested nesting) {
	nested = nesting{
		base:     s.pullBases(t.repo),
		roster:   t.roster,
		created:  map[string]string{},
		fallback: t.call.FolderKey,
	}
	imported := func(branch string) bool {
		_, found := t.roster.byBranch[branch]
		return found
	}
	for _, ancestor := range ancestorsOf(t.branch, t.defaultBranch, nested.base, imported) {
		if key := s.importAncestor(t, nested, ancestor); key != "" {
			nested.created[ancestor] = key
		}
	}
	return nested
}

func (s *Service) importAncestor(
	t target,
	nested nesting,
	branch string,
) string {
	path, err := s.allocate(t.call.SpaceID, branch)
	if err != nil {
		s.warn(err)
		return ""
	}
	stored, err := s.provisionBranch(t.attempt(branch, path, nested.parentOf(branch), nil))
	s.warn(err)
	if stored.ID == "" {
		return ""
	}
	s.warn(s.mint(t.call.SpaceID, stored))
	return stored.Spec.Key
}

func ancestorsOf(
	branch string,
	defaultBranch string,
	base map[string]string,
	stop func(branch string) bool,
) (ancestors []string) {
	visited := map[string]bool{branch: true}
	for current := base[branch]; current != "" && current != defaultBranch; current = base[current] {
		if stop(current) || visited[current] {
			break
		}
		visited[current] = true
		ancestors = append(ancestors, current)
	}
	slices.Reverse(ancestors)
	return ancestors
}

func (s *Service) pullBases(repo string) (base map[string]string) {
	base = map[string]string{}
	for _, link := range s.deps.Forge.OpenPullRequests(repo) {
		if link.Head != "" && link.Base != "" {
			base[link.Head] = link.Base
		}
	}
	return base
}
