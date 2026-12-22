package daemon

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

func readPackage(
	path string,
) (
	version string,
	digest string,
	readable bool,
) {
	subj, err := manifest.LoadSubject(path)
	raw, readErr := os.ReadFile(filepath.Clean(path))
	sum := sha256.Sum256(raw)
	return subj.Version, hex.EncodeToString(sum[:]), err == nil && readErr == nil
}
