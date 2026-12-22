package permission

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type levelling struct {
	canonical []string
}

func NewLevels(
	canonical []string,
) Levels {
	return &levelling{canonical: slices.Clone(canonical)}
}

func (p *levelling) Available(
	d *spawn.AliasDescriptor,
) []string {
	if d == nil || d.PermissionLevels == nil {
		return nil
	}
	declared := d.PermissionLevels.Levels
	return slices.DeleteFunc(slices.Clone(p.canonical), func(level string) bool {
		_, ok := declared[level]
		return !ok
	})
}

func (p *levelling) Resolve(
	available []string,
	desired string,
) string {
	if slices.Contains(available, desired) {
		return desired
	}
	start := max(slices.Index(p.canonical, desired), 0)
	for _, ladder := range [][]string{p.canonical[start:], p.canonical} {
		if level, found := firstOffered(ladder, available); found {
			return level
		}
	}
	return desired
}

func firstOffered(
	ladder []string,
	available []string,
) (
	level string,
	found bool,
) {
	for _, candidate := range ladder {
		if slices.Contains(available, candidate) {
			return candidate, true
		}
	}
	return "", false
}
