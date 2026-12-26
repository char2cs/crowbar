package ignore

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
)

const parentDir = ".."

type Matcher struct {
	layers []layer
}

func New(
	sources []Source,
) *Matcher {
	layers := make([]layer, 0, len(sources))
	for _, source := range sources {
		layers = append(layers, newIgnoreLayer(source))
	}
	slices.SortStableFunc(layers, compareLayerDepth)
	return &Matcher{layers: layers}
}

func compareLayerDepth(
	a layer,
	b layer,
) int {
	return cmp.Compare(pathDepth(a.base), pathDepth(b.base))
}

func (m *Matcher) MatchFile(
	absPath string,
) bool {
	return m.match(absPath, ignoreKindFile)
}

func (m *Matcher) MatchDir(
	absPath string,
) bool {
	return m.match(absPath, ignoreKindDir)
}

func (m *Matcher) match(
	absPath string,
	kind entryKind,
) bool {
	prefixes := pathPrefixes(filepath.Clean(absPath))
	last := len(prefixes) - 1
	for i, prefix := range prefixes {
		if m.ignored(prefix, kindAt(i, last, kind)) {
			return true
		}
	}
	return false
}

func kindAt(
	index int,
	last int,
	leaf entryKind,
) entryKind {
	if index < last {
		return ignoreKindDir
	}
	return leaf
}

func (m *Matcher) ignored(
	prefix string,
	kind entryKind,
) bool {
	ignored := IsExcluded(filepath.Base(prefix))
	for _, ignoreRules := range m.layers {
		if p, found := ignoreRules.lastMatch(prefix, kind); found {
			ignored = !p.negate
		}
	}
	return ignored
}

func (l layer) lastMatch(
	absPath string,
	kind entryKind,
) (
	last pattern,
	found bool,
) {
	rel, ok := relativeBelow(l.base, absPath)
	if !ok {
		return pattern{}, false
	}
	rel = filepath.ToSlash(rel)
	for _, p := range l.patterns {
		if p.matches(rel, kind) {
			last, found = p, true
		}
	}
	return last, found
}

func relativeBelow(
	base string,
	absPath string,
) (
	rel string,
	ok bool,
) {
	rel, err := filepath.Rel(base, absPath)
	if err != nil {
		return "", false
	}
	isBase := rel == "."
	isOutside := rel == parentDir || strings.HasPrefix(rel, parentDir+string(filepath.Separator))
	return rel, !isBase && !isOutside
}

func newIgnoreLayer(
	source Source,
) layer {
	patterns := make([]pattern, 0, len(source.Lines))
	for _, line := range source.Lines {
		if p, ok := parseIgnorePattern(line); ok {
			patterns = append(patterns, p)
		}
	}
	return layer{base: filepath.Clean(source.Base), patterns: patterns}
}

func pathDepth(
	p string,
) int {
	return strings.Count(p, string(filepath.Separator))
}

func pathPrefixes(
	clean string,
) []string {
	var prefixes []string
	for i := 1; i < len(clean); i++ {
		if clean[i] == filepath.Separator {
			prefixes = append(prefixes, clean[:i])
		}
	}
	return append(prefixes, clean)
}
