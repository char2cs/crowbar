package place

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

func Candidates(
	scope tree.Scope,
) (
	roots []Candidate,
) {
	for _, path := range scope.Allocated {
		roots = append(roots, Candidate{Path: path, Allocated: true})
	}
	if scope.Space != "" {
		roots = append(roots, Candidate{Path: scope.Space})
	}
	return roots
}

type Candidate struct {
	Path      string
	Allocated bool
}
