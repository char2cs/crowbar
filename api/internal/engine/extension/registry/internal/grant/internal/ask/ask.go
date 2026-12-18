package ask

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

type Ask struct {
	Capabilities []capability.Capability
	Templates    map[string]Template
	Tools        []Tool
}

func (a Ask) Wanted() []capability.Capability {
	return unique(a.Capabilities)
}

func unique[T cmp.Ordered](items []T) []T {
	sorted := slices.Clone(items)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}
