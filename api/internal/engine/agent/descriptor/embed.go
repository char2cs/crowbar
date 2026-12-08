package descriptor

import (
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

//go:embed descriptors/*.yaml descriptors/*.json
var embedded embed.FS

const (
	embeddedDir = "descriptors"
	overrideDir = "descriptors"
	yamlSuffix  = ".yaml"

	modelManifestFile = embeddedDir + "/model-manifest.json"
)

func embeddedFile(id string) (
	data []byte,
	err error,
) {
	return embedded.ReadFile(embeddedDir + "/" + id + yamlSuffix)
}

func hasEmbedded(id string) bool {
	_, err := embeddedFile(id)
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

func overridePath(
	homeDir string,
	id string,
) string {
	if homeDir == "" {
		return ""
	}
	return filepath.Join(homeDir, overrideDir, id+yamlSuffix)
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

func allIDs(homeDir string) (
	ids map[string]struct{},
	err error,
) {
	entries, err := embedded.ReadDir(embeddedDir)
	if err != nil {
		return nil, err
	}
	ids = idSet(entries)
	if homeDir == "" {
		return ids, nil
	}
	for id := range idSet(overrideEntries(homeDir)) {
		ids[id] = struct{}{}
	}
	return ids, nil
}
