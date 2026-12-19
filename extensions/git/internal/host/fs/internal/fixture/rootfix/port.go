package rootfix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

func Seeded(t *testing.T) entry.Files {
	t.Helper()
	files, source, _ := NewFiles(t)
	for _, name := range []string{"/repo/b.txt", "/repo/sub/c.txt"} {
		if err := source.Write(name, []byte("data")); err != nil {
			t.Fatal(err)
		}
	}
	return files
}
