package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ManifestName = "crowbar.extension.yaml"
	filesKey     = "files:"
	defaultWasm  = "extension.wasm"
)

var ErrIdentity = errors.New("extkit: manifest has no id or version")

type Manifest struct {
	ID      string `yaml:"id"`
	Version string `yaml:"version"`
	World   string `yaml:"world"`
	Wasm    string `yaml:"wasm"`
}

func ReadManifest(
	path string,
) (
	spec Manifest,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest: %w", err)
	}
	if err = yaml.Unmarshal(raw, &spec); err != nil {
		return Manifest{}, fmt.Errorf("read manifest %s: %w", path, err)
	}
	if spec.ID == "" || spec.Version == "" {
		return Manifest{}, fmt.Errorf("read manifest %s: %w", path, ErrIdentity)
	}
	if spec.Wasm == "" {
		spec.Wasm = defaultWasm
	}
	return spec, nil
}

func WithFiles(
	spec []byte,
	digests map[string]string,
) []byte {
	var out bytes.Buffer
	skipping := false
	for _, line := range strings.SplitAfter(string(spec), "\n") {
		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if strings.HasPrefix(line, filesKey) {
			skipping = true
			continue
		}
		if skipping && indented {
			continue
		}
		skipping = false
		out.WriteString(line)
	}
	if out.Len() > 0 && !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
		out.WriteString("\n")
	}
	out.WriteString(filesKey + "\n")
	for _, name := range slices.Sorted(maps.Keys(digests)) {
		fmt.Fprintf(&out, "  %s: %s\n", name, digests[name])
	}
	return out.Bytes()
}

func StagedFiles(
	stage string,
) (
	names []string,
	err error,
) {
	err = filepath.WalkDir(stage, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		relative, relErr := filepath.Rel(stage, path)
		if relErr != nil {
			return relErr
		}
		names = append(names, filepath.ToSlash(relative))
		return nil
	})
	slices.Sort(names)
	return names, err
}
