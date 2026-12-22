package build

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const (
	packageSuffix = ".crowbar-ext"
	archiveMode   = 0o644
)

func Pack(
	source string,
	stage string,
	out string,
) (
	path string,
	err error,
) {
	spec, err := manifest.ReadManifest(source)
	if err != nil {
		return "", fmt.Errorf("pack: %w", err)
	}
	if err = sealManifest(source, stage); err != nil {
		return "", fmt.Errorf("pack %s: %w", spec.ID, err)
	}
	if err = os.MkdirAll(out, config.DirMode); err != nil {
		return "", fmt.Errorf("pack %s: %w", spec.ID, err)
	}
	path = filepath.Join(out, spec.ID+"-"+spec.Version+packageSuffix)
	if err = zipStage(stage, path); err != nil {
		return "", fmt.Errorf("pack %s: %w", spec.ID, err)
	}
	return path, nil
}

func sealManifest(
	source string,
	stage string,
) (
	err error,
) {
	root, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	names, err := manifest.StagedFiles(stage)
	if err != nil {
		return err
	}
	digests := map[string]string{}
	for _, name := range names {
		if name == manifest.ManifestName {
			continue
		}
		if digests[name], err = digestOf(root, name); err != nil {
			return err
		}
	}
	raw, err := os.ReadFile(filepath.Clean(source))
	if err != nil {
		return err
	}
	return root.WriteFile(manifest.ManifestName, manifest.WithFiles(raw, digests), config.FileMode)
}

func digestOf(
	root *os.Root,
	name string,
) (
	digest string,
	err error,
) {
	raw, err := root.ReadFile(name)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func zipStage(
	stage string,
	target string,
) (
	err error,
) {
	names, err := manifest.StagedFiles(stage)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Clean(target), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, config.FileMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	root, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	archive := zip.NewWriter(file)
	for _, name := range names {
		if err = addEntry(archive, root, name); err != nil {
			return errors.Join(err, archive.Close())
		}
	}
	return archive.Close()
}

func addEntry(
	archive *zip.Writer,
	root *os.Root,
	name string,
) error {
	body, err := root.ReadFile(name)
	if err != nil {
		return err
	}
	header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)}
	header.SetMode(archiveMode)
	entry, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = entry.Write(body)
	return err
}
