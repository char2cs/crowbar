package coverage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

const (
	guestDir   = "src"
	uiDir      = "ui"
	guestExt   = ".rs"
	nodeModule = "node_modules"
)

type sample struct {
	manifest manifest.Coverage
	guest    string
	goGuest  string
	ui       string
}

func loadSamples(
	dirs []string,
) (
	samples []sample,
	err error,
) {
	for _, dir := range dirs {
		sample, loadErr := loadSample(dir)
		if loadErr != nil {
			return nil, fmt.Errorf("load sample %s: %w", dir, loadErr)
		}
		samples = append(samples, sample)
	}
	return samples, nil
}

func loadSample(
	dir string,
) (
	loaded sample,
	err error,
) {
	source := os.DirFS(dir)
	raw, err := fs.ReadFile(source, manifest.FileName)
	if err != nil {
		return sample{}, err
	}
	if err = yaml.Unmarshal(raw, &loaded.manifest); err != nil {
		return sample{}, err
	}
	if loaded.guest, err = concatenated(source, guestDir, guestExt); err != nil {
		return sample{}, err
	}
	if loaded.goGuest, err = goSources(source); err != nil {
		return sample{}, err
	}
	if loaded.ui, err = concatenated(source, uiDir, ""); err != nil {
		return sample{}, err
	}
	return loaded, nil
}

func concatenated(
	source fs.FS,
	root string,
	suffix string,
) (
	text string,
	err error,
) {
	var out strings.Builder
	err = fs.WalkDir(source, root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if errors.Is(walkErr, fs.ErrNotExist) {
			return fs.SkipAll
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && entry.Name() == nodeModule {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, suffix) {
			return nil
		}
		body, readErr := fs.ReadFile(source, path)
		out.Write(body)
		return readErr
	})
	return out.String(), err
}
