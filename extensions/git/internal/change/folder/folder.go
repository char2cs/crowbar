package folder

import "cmp"

type Folder struct {
	Key     string
	Kind    Kind
	Path    string
	Branch  string
	Head    string
	Locked  bool
	Merging bool
}

func (f Folder) Ref() string {
	return cmp.Or(f.Branch, f.Head)
}
