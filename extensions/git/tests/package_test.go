//go:build package

package acceptance

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	envPackage      = "GIT_PACKAGE"
	manifestName    = "crowbar.extension.yaml"
	maxPackageBytes = 32 << 20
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

func must(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openPackage(t *testing.T) (
	archive *zip.ReadCloser,
	info os.FileInfo,
) {
	t.Helper()
	path := os.Getenv(envPackage)
	if path == "" {
		t.Fatalf("%s must name the built .crowbar-ext", envPackage)
	}
	info, err := os.Stat(path)
	must(t, err)
	archive, err = zip.OpenReader(path)
	must(t, err)
	t.Cleanup(func() { must(t, archive.Close()) })
	return archive, info
}

func readEntry(
	t *testing.T,
	file *zip.File,
) []byte {
	t.Helper()
	handle, err := file.Open()
	must(t, err)
	defer func() { must(t, handle.Close()) }()
	data, err := io.ReadAll(handle)
	must(t, err)
	return data
}

func packedEntries(
	t *testing.T,
	archive *zip.ReadCloser,
) (
	manifest packedManifest,
	entries map[string][]byte,
) {
	t.Helper()
	entries = map[string][]byte{}
	for _, file := range archive.File {
		entries[file.Name] = readEntry(t, file)
	}
	raw, found := entries[manifestName]
	if !found {
		t.Fatalf("package has no %s", manifestName)
	}
	must(t, yaml.Unmarshal(raw, &manifest))
	return manifest, entries
}

func TestPackageWithinSizeBudget(t *testing.T) {
	_, info := openPackage(t)
	if info.Size() <= 0 || info.Size() > maxPackageBytes {
		t.Fatalf("package size %d outside (0, %d]", info.Size(), maxPackageBytes)
	}
}

func (manifest packedManifest) complete() bool {
	hasIdentity := manifest.ID != "" && manifest.Version != ""
	return hasIdentity && len(manifest.Files) > 0
}

func requireHash(
	t *testing.T,
	entries map[string][]byte,
	path string,
	want string,
) {
	t.Helper()
	data, packed := entries[path]
	if !packed {
		t.Fatalf("listed file %s missing from package", path)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("%s hash %s, manifest says %s", path, got, want)
	}
}

func requireListed(
	t *testing.T,
	manifest packedManifest,
	entries map[string][]byte,
) {
	t.Helper()
	for name := range entries {
		_, listed := manifest.Files[name]
		if !listed && name != manifestName {
			t.Fatalf("packed file %s is not listed", name)
		}
	}
}

func TestManifestHashesMatchPackedFiles(t *testing.T) {
	archive, _ := openPackage(t)
	manifest, entries := packedEntries(t, archive)
	if !manifest.complete() {
		t.Fatalf("manifest lacks id, version or files: %+v", manifest)
	}
	for path, want := range manifest.Files {
		t.Run(path, func(t *testing.T) {
			requireHash(t, entries, path, want)
		})
	}
	requireListed(t, manifest, entries)
}
