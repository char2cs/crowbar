package backup

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/hometree"
)

func Measure(
	h home.Home,
	extra []string,
) (
	hometree.Stats,
	error,
) {
	stats, err := measureState(h.State())
	if err != nil || stats.Files == 0 {
		return stats, err
	}
	matches, err := extraMatches(h, extra)
	if err != nil {
		return hometree.Stats{}, err
	}
	for _, path := range matches {
		more, err := measureState(path)
		if err != nil {
			return hometree.Stats{}, err
		}
		stats.Files += more.Files
		stats.Bytes += more.Bytes
	}
	return stats, nil
}

func measureState(
	dir string,
) (
	hometree.Stats,
	error,
) {
	stats, err := hometree.Scan(dir)
	if err != nil {
		return hometree.Stats{}, fmt.Errorf("migrate: backup: measure %s: %w", dir, err)
	}
	return stats, stats.Unsupported
}

func extraMatches(
	h home.Home,
	patterns []string,
) (
	out []string,
	err error,
) {
	for _, pattern := range patterns {
		local := filepath.FromSlash(pattern)
		if !filepath.IsLocal(local) || strings.HasPrefix(pattern, filepath.Base(h.State())+"/") {
			return nil, fmt.Errorf("migrate: backup: %q is not a path under the home outside state/", pattern)
		}
		var matches []string
		matches, err = filepath.Glob(filepath.Join(h.Root(), local))
		if err != nil {
			return nil, fmt.Errorf("migrate: backup: %q: %w", pattern, err)
		}
		out = append(out, matches...)
	}
	return out, nil
}
