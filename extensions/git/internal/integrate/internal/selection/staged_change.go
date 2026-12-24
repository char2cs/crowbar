package selection

import "cmp"

type stagedChange struct {
	path    string
	removed string
}

func (c stagedChange) name() string {
	return cmp.Or(c.path, c.removed)
}

func (c stagedChange) paths() []string {
	if c.path == "" {
		return []string{c.removed}
	}
	if c.removed == "" {
		return []string{c.path}
	}
	return []string{c.path, c.removed}
}
