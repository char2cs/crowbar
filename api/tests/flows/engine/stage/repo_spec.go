package stage

import "github.com/char2cs/crowbar/api/tests/flows/engine/stage/bigtree"

type RepoSpec struct {
	Commits int
	Origin  bool
	Tree    bigtree.Shape
	Changed int
	Lines   int
}
