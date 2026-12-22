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

type coverageSample struct {
	manifest manifest.Coverage
	guest    string
	goGuest  string
	ui       string
}

func loadSamples(
	dirs []string,
) (
	samples []coverageSample,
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
	sample coverageSample,
	err error,
) {
	source := os.DirFS(dir)
	raw, err := fs.ReadFile(source, manifest.ManifestName)
	if err != nil {
		return coverageSample{}, err
	}
	if err = yaml.Unmarshal(raw, &sample.manifest); err != nil {
		return coverageSample{}, err
	}
	if sample.guest, err = concatenated(source, guestDir, guestExt); err != nil {
		return coverageSample{}, err
	}
	if sample.goGuest, err = goSources(source); err != nil {
		return coverageSample{}, err
	}
	if sample.ui, err = concatenated(source, uiDir, ""); err != nil {
		return coverageSample{}, err
	}
	return sample, nil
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
