package ask

import (
	"cmp"
	"slices"
)

type Request struct {
	Capabilities []Permission
	Templates    map[string]Template
	Tools        []Tool
}

func (a Request) Wanted() []Permission {
	return unique(a.Capabilities)
}

func unique[T cmp.Ordered](items []T) []T {
	sorted := slices.Clone(items)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}
