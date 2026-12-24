package pathlock

import (
	"slices"
	"strings"
)

type claim struct {
	paths   []string
	subtree bool
	granted chan struct{}
}

func newClaim(
	paths []string,
) *claim {
	folded := make([]string, len(paths))
	for i, path := range paths {
		folded[i] = strings.ToLower(path)
	}
	return &claim{paths: folded, granted: make(chan struct{})}
}

func (c *claim) conflicts(
	other *claim,
) bool {
	meets := same
	if c.subtree || other.subtree {
		meets = nested
	}
	return slices.ContainsFunc(c.paths, func(path string) bool {
		return slices.ContainsFunc(other.paths, func(taken string) bool { return meets(path, taken) })
	})
}

func (c *claim) isGranted() bool {
	select {
	case <-c.granted:
		return true
	default:
		return false
	}
}

func same(
	path string,
	taken string,
) bool {
	return path == taken
}

func nested(
	path string,
	taken string,
) bool {
	isNested := path == taken || below(path, taken) || below(taken, path)
	return isNested
}

func below(
	path string,
	dir string,
) bool {
	return strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/")
}
