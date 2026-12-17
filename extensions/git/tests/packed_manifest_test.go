//go:build package

package extension

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func must(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func loadPackage(t *testing.T) (
	manifest packedManifest,
	entries map[string][]byte,
	info os.FileInfo,
) {
	t.Helper()
	archive, info, err := openPackage()
	must(t, err)
	t.Cleanup(func() { must(t, archive.Close()) })
	manifest, entries, err = packedEntries(archive)
	must(t, err)
	return manifest, entries, info
}

func TestPackageWithinSizeBudget(t *testing.T) {
	_, _, info := loadPackage(t)
	if info.Size() <= 0 || info.Size() > maxPackageBytes {
		t.Fatalf("package size %d outside (0, %d]", info.Size(), maxPackageBytes)
	}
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
	manifest, entries, _ := loadPackage(t)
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
