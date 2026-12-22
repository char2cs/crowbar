package probe

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"
)

func Digest(
	t *testing.T,
	home string,
) (
	sums map[string]string,
) {
	t.Helper()
	sums = map[string]string{}
	err := filepath.WalkDir(home, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		return recordDigest(home, path, sums)
	})
	require.NoError(t, err)
	return sums
}

func recordDigest(
	home string,
	path string,
	sums map[string]string,
) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	rel, err := filepath.Rel(home, path)
	sums[rel] = hex.EncodeToString(sum[:])
	return err
}
