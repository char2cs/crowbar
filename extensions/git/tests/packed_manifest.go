//go:build package

package extension

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	envPackage      = "GIT_PACKAGE"
	manifestName    = "crowbar.extension.yaml"
	maxPackageBytes = 32 << 20
)

var (
	errNoPackage  = errors.New("GIT_PACKAGE must name the built .crowbar-ext")
	errNoManifest = errors.New("package has no " + manifestName)
)

type packedManifest struct {
	ID          string            `yaml:"id"`
	Version     string            `yaml:"version"`
	Files       map[string]string `yaml:"files"`
	Contributes struct {
		Actions []struct {
			ID string `yaml:"id"`
		} `yaml:"actions"`
	} `yaml:"contributes"`
}

func (manifest packedManifest) complete() bool {
	hasIdentity := manifest.ID != "" && manifest.Version != ""
	return hasIdentity && len(manifest.Files) > 0
}

func openPackage() (
	archive *zip.ReadCloser,
	info os.FileInfo,
	err error,
) {
	path := os.Getenv(envPackage)
	if path == "" {
		return nil, nil, errNoPackage
	}
	info, err = os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open package: %w", err)
	}
	archive, err = zip.OpenReader(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open package: %w", err)
	}
	return archive, info, nil
}

func readEntry(
	file *zip.File,
) (
	data []byte,
	err error,
) {
	handle, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("read entry %s: %w", file.Name, err)
	}
	data, err = io.ReadAll(handle)
	return data, errors.Join(err, handle.Close())
}

func packedEntries(
	archive *zip.ReadCloser,
) (
	manifest packedManifest,
	entries map[string][]byte,
	err error,
) {
	entries = map[string][]byte{}
	for _, file := range archive.File {
		if entries[file.Name], err = readEntry(file); err != nil {
			return packedManifest{}, nil, err
		}
	}
	raw, found := entries[manifestName]
	if !found {
		return packedManifest{}, nil, errNoManifest
	}
	if err = yaml.Unmarshal(raw, &manifest); err != nil {
		return packedManifest{}, nil, fmt.Errorf("decode %s: %w", manifestName, err)
	}
	return manifest, entries, nil
}
