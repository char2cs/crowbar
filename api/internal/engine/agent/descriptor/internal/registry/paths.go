package registry

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const (
	embeddedDir = "descriptors"
	overrideDir = "descriptors"
	yamlSuffix  = ".yaml"

	modelManifestFile = embeddedDir + "/model-manifest.json"

	idLetters    = "abcdefghijklmnopqrstuvwxyz"
	idDigits     = "0123456789"
	idSeparators = "_-"
)

func InstallableID(id string) bool {
	if id == "" || !strings.ContainsRune(idLetters, rune(id[0])) {
		return false
	}
	return !strings.ContainsFunc(id, notIDRune)
}

func notIDRune(r rune) bool {
	return !strings.ContainsRune(idLetters+idDigits+idSeparators, r)
}

func (r *registry) Sources() (
	[]report.Source,
	error,
) {
	return r.listSources()
}

func (r *registry) EmbeddedSource(id string) (
	report.Source,
	bool,
) {
	if !validID(id) {
		return report.Source{}, false
	}
	raw, err := r.embeddedFile(id)
	if err != nil {
		return report.Source{}, false
	}
	return report.Source{ID: id, Raw: raw}, true
}

func (r *registry) OverridePath(id string) string {
	if r.homeDir == "" {
		return ""
	}
	return filepath.Join(r.homeDir, overrideDir, id+yamlSuffix)
}

func (r *registry) Custom(id string) bool {
	if !InstallableID(id) || r.hasEmbedded(id) {
		return false
	}
	source, found := r.sourceOf(id)
	return found && source.Path != ""
}

func (r *registry) ModelManifest() []byte {
	data, err := fs.ReadFile(r.files, modelManifestFile)
	if err != nil {
		return nil
	}
	return data
}

func (r *registry) embeddedFile(id string) (
	data []byte,
	err error,
) {
	return fs.ReadFile(r.files, embeddedDir+"/"+id+yamlSuffix)
}

func (r *registry) hasEmbedded(id string) bool {
	_, err := r.embeddedFile(id)
	return err == nil
}

func overrideEntries(homeDir string) []fs.DirEntry {
	dir := filepath.Join(homeDir, overrideDir)
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("agents: list descriptor overrides", "dir", dir, "err", err)
	}
	return entries
}

func validID(id string) bool {
	if hasPathSyntax(id) {
		return false
	}
	return id == filepath.Base(id)
}

func hasPathSyntax(id string) bool {
	return id == "" || hasSeparatorOrDots(id)
}

func hasSeparatorOrDots(id string) bool {
	return strings.ContainsAny(id, `/\`) || strings.Contains(id, "..")
}

func idSet(entries []fs.DirEntry) (ids map[string]struct{}) {
	ids = map[string]struct{}{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), yamlSuffix) {
			continue
		}
		if id := strings.TrimSuffix(entry.Name(), yamlSuffix); validID(id) {
			ids[id] = struct{}{}
		}
	}
	return ids
}

func (r *registry) allIDs() (
	ids map[string]struct{},
	err error,
) {
	entries, err := fs.ReadDir(r.files, embeddedDir)
	if err != nil {
		return nil, err
	}
	ids = idSet(entries)
	if r.homeDir == "" {
		return ids, nil
	}
	for id := range idSet(overrideEntries(r.homeDir)) {
		ids[id] = struct{}{}
	}
	return ids, nil
}

func (r *registry) listSources() (
	out []report.Source,
	err error,
) {
	ids, err := r.allIDs()
	if err != nil {
		return nil, fmt.Errorf("agents: list embedded descriptors: %w", err)
	}
	out = make([]report.Source, 0, len(ids))
	for id := range ids {
		if src, ok := r.sourceOf(id); ok {
			out = append(out, src)
		}
	}
	slices.SortFunc(out, compareSources)
	return out, nil
}

func compareSources(
	left report.Source,
	right report.Source,
) int {
	return cmp.Compare(left.ID, right.ID)
}

func (r *registry) sourceOf(
	id string,
) (
	report.Source,
	bool,
) {
	if path := r.OverridePath(id); path != "" {
		if raw, err := os.ReadFile(filepath.Clean(path)); err == nil {
			return report.Source{ID: id, Path: path, Raw: raw}, true
		}
	}
	return r.EmbeddedSource(id)
}
