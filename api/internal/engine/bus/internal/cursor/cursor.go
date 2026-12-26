package cursor

import "maps"

type Cursor map[string]int64

func (c Cursor) Seq(
	source string,
) (
	seq int64,
) {
	return c[source]
}

func (c Cursor) Merge(
	other Cursor,
) (
	merged Cursor,
) {
	merged = maps.Clone(c)
	if merged == nil {
		merged = Cursor{}
	}
	for source, seq := range other {
		merged[source] = max(merged[source], seq)
	}
	return merged
}

func sources(
	a Cursor,
	b Cursor,
) (
	all map[string]struct{},
) {
	all = make(map[string]struct{}, len(a)+len(b))
	for source := range a {
		all[source] = struct{}{}
	}
	for source := range b {
		all[source] = struct{}{}
	}
	return all
}
