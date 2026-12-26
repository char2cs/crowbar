package manifestdoc

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
)

const (
	manifestCacheSubdir = "model-manifest-cache"
	manifestKeyBytes    = 8
)

func worthCaching(
	doc manifest.Doc,
	cachePath string,
	disk *manifest.Doc,
) bool {
	if cachePath == "" {
		return false
	}
	return disk == nil || !doc.UpdatedAt().Before(disk.UpdatedAt())
}

func readManifestCache(
	homeDir string,
	url string,
) (
	path string,
	doc *manifest.Doc,
) {
	if homeDir == "" {
		return "", nil
	}
	path = manifestCachePath(homeDir, url)
	cached, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return path, nil
	}
	parsed, ok := manifest.Parse(cached)
	if !ok {
		return path, nil
	}
	return path, &parsed
}

func manifestCachePath(
	homeDir string,
	url string,
) string {
	sum := sha256.Sum256([]byte(url))
	name := hex.EncodeToString(sum[:manifestKeyBytes]) + ".json"
	return filepath.Join(homeDir, manifestCacheSubdir, name)
}

func saveManifestCache(
	path string,
	raw []byte,
) {
	err := os.MkdirAll(filepath.Dir(path), manifest.CacheDirMode)
	if err == nil {
		err = os.WriteFile(path, raw, manifest.CacheFileMode)
	}
	if err != nil {
		slog.Warn("discovery: manifest cache not saved", "path", path, "err", err)
	}
}
