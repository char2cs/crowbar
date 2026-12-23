package layout_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

func members() map[string][]byte {
	return map[string][]byte{
		"a":               []byte("one"),
		"ui/assets/b.js":  []byte("two"),
		"ui/assets/empty": {},
	}
}

func digests(
	files map[string][]byte,
) (
	sums map[string]string,
) {
	sums = map[string]string{}
	for name, content := range files {
		sum := sha256.Sum256(content)
		sums[name] = hex.EncodeToString(sum[:])
	}
	return sums
}

func TestWriteTree(t *testing.T) {
	writers := []struct {
		name  string
		write func(dir string, files map[string][]byte) error
	}{
		{name: "unsynced", write: layout.Write},
		{name: "durable", write: layout.WriteDurable},
	}
	for _, writer := range writers {
		t.Run(writer.name, func(t *testing.T) {
			dir := t.TempDir()

			require.NoError(t, writer.write(dir, members()))

			held, err := layout.Holds(dir, members())
			require.NoError(t, err)
			require.True(t, held)
			require.Error(t, writer.write(dir, members()), "an existing member is never overwritten")
			require.Error(t, writer.write(t.TempDir(), map[string][]byte{"../escape": []byte("x")}))
			require.Error(t, writer.write(filepath.Join(dir, "absent"), members()))
		})
	}
}

func TestHolds(t *testing.T) {
	tests := []struct {
		name    string
		damage  func(dir string) error
		want    bool
		wantErr bool
	}{
		{name: "intact", damage: func(string) error { return nil }, want: true},
		{name: "missing member", damage: func(dir string) error {
			return os.Remove(filepath.Join(dir, "a"))
		}},
		{name: "short member", damage: func(dir string) error {
			return os.Truncate(filepath.Join(dir, "a"), 1)
		}},
		{name: "zeroed member", damage: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "a"), make([]byte, 3), layout.FileMode)
		}},
		{name: "extra member", damage: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "ui", "extra"), nil, layout.FileMode)
		}},
		{name: "a link in place of a member", damage: func(dir string) error {
			if err := os.Remove(filepath.Join(dir, "a")); err != nil {
				return err
			}
			return os.Symlink(filepath.Join("ui", "assets", "b.js"), filepath.Join(dir, "a"))
		}},
		{name: "no directory", damage: os.RemoveAll},
		{name: "a file in place of the directory", damage: func(dir string) error {
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
			return os.WriteFile(dir, nil, layout.FileMode)
		}},
		{name: "an unreadable parent", damage: func(dir string) error {
			if err := os.RemoveAll(filepath.Dir(dir)); err != nil {
				return err
			}
			return os.WriteFile(filepath.Dir(dir), nil, layout.FileMode)
		}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "version", "1.0.0")
			require.NoError(t, os.MkdirAll(dir, layout.DirMode))
			require.NoError(t, layout.Write(dir, members()))
			require.NoError(t, tt.damage(dir))

			held, err := layout.Holds(dir, members())
			byDigest, digestErr := layout.HoldsDigests(dir, digests(members()))

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, held)
			require.Equal(t, tt.wantErr, digestErr != nil)
			require.Equal(t, tt.want, byDigest)
		})
	}
}
