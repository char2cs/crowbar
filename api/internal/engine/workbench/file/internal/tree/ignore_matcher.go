package tree

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
)

const parentDir = ".."

type IgnoreMatcher struct {
	layers []ignoreLayer
}

func NewIgnoreMatcher(
	sources []IgnoreSource,
) *IgnoreMatcher {
	layers := make([]ignoreLayer, 0, len(sources))
	for _, source := range sources {
		layers = append(layers, newIgnoreLayer(source))
	}
	slices.SortStableFunc(layers, compareLayerDepth)
	return &IgnoreMatcher{layers: layers}
}

func compareLayerDepth(
	a ignoreLayer,
	b ignoreLayer,
) int {
	return cmp.Compare(pathDepth(a.base), pathDepth(b.base))
}

func NewDefaultMatcher() *IgnoreMatcher {
	return NewIgnoreMatcher(nil)
}

func (m *IgnoreMatcher) MatchFile(
	absPath string,
) bool {
	return m.match(absPath, ignoreKindFile)
}

func (m *IgnoreMatcher) MatchDir(
	absPath string,
) bool {
	return m.match(absPath, ignoreKindDir)
}

func (m *IgnoreMatcher) match(
	absPath string,
	kind ignoreEntryKind,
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
	leaf ignoreEntryKind,
) ignoreEntryKind {
	if index < last {
		return ignoreKindDir
	}
	return leaf
}

func (m *IgnoreMatcher) ignored(
	prefix string,
	kind ignoreEntryKind,
) bool {
	ignored := IsDefaultExcluded(filepath.Base(prefix))
	for _, layer := range m.layers {
		if p, found := layer.lastMatch(prefix, kind); found {
			ignored = !p.negate
		}
	}
	return ignored
}

func (l ignoreLayer) lastMatch(
	absPath string,
	kind ignoreEntryKind,
) (
	last ignorePattern,
	found bool,
) {
	rel, ok := relativeBelow(l.base, absPath)
	if !ok {
		return ignorePattern{}, false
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
	source IgnoreSource,
) ignoreLayer {
	patterns := make([]ignorePattern, 0, len(source.Lines))
	for _, line := range source.Lines {
		if p, ok := parseIgnorePattern(line); ok {
			patterns = append(patterns, p)
		}
	}
	return ignoreLayer{base: filepath.Clean(source.Base), patterns: patterns}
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
