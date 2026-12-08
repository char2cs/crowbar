package descriptor

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

type Source = conform.Source

func listSources(homeDir string) (
	out []Source,
	err error,
) {
	ids, err := allIDs(homeDir)
	if err != nil {
		return nil, fmt.Errorf("agents: list embedded descriptors: %w", err)
	}
	out = make([]Source, 0, len(ids))
	for id := range ids {
		if src, ok := sourceOf(homeDir, id); ok {
			out = append(out, src)
		}
	}
	slices.SortFunc(out, compareSources)
	return out, nil
}

func compareSources(
	left Source,
	right Source,
) int {
	return cmp.Compare(left.ID, right.ID)
}

func sourceFor(
	homeDir string,
	id string,
) (
	Source,
	bool,
) {
	if !validID(id) {
		return Source{}, false
	}
	return sourceOf(homeDir, id)
}

func embeddedSource(id string) (
	Source,
	bool,
) {
	if !validID(id) {
		return Source{}, false
	}
	raw, err := embeddedFile(id)
	if err != nil {
		return Source{}, false
	}
	return Source{ID: id, Raw: raw}, true
}

func sourceOf(
	homeDir string,
	id string,
) (
	Source,
	bool,
) {
	if path := overridePath(homeDir, id); path != "" {
		if raw, err := os.ReadFile(filepath.Clean(path)); err == nil {
			return Source{ID: id, Path: path, Raw: raw}, true
		}
	}
	return embeddedSource(id)
}
