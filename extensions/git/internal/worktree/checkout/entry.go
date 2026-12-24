package checkout

import "cmp"

type Entry struct {
	Path     string
	Branch   string
	Head     string
	Prunable bool
	Locked   bool
}

func (e Entry) Ref() string {
	return cmp.Or(e.Branch, e.Head)
}
