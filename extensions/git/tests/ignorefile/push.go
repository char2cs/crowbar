package ignorefile

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"
)

func (w *World) SetIgnorePatterns(
	_ string,
	key string,
	patterns []string,
) error {
	if w.PushErr != nil {
		return w.PushErr
	}
	w.Pushes++
	w.Patterns[key] = slices.Clone(patterns)
	return nil
}

func (w *World) Set(
	_ string,
	key string,
	shown badge.Badge,
) error {
	if w.BadgeErr != nil {
		return w.BadgeErr
	}
	w.Badges[key] = shown
	return nil
}

func (w *World) Clear(
	_ string,
	key string,
) error {
	delete(w.Badges, key)
	return nil
}
