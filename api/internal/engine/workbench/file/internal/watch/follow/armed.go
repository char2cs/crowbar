package follow

import "github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"

type armed struct {
	tree    Tree
	chain   chain
	touched chan struct{}
	taken   chan struct{}
	whole   bool
}

func (a armed) anchor() subtree.Anchor {
	return subtree.Anchor{
		Entries: a.chain.entries,
		Touched: func() { offer(a.touched) },
		Taken:   func() { offer(a.taken) },
	}
}
