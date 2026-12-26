package fake_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

func TestDiskPathsSeesWhatIsOnDisk(t *testing.T) {
	dir := t.TempDir()
	for path, want := range map[string]bool{dir: true, filepath.Join(dir, "gone"): false} {
		got, err := fake.DiskPaths{}.Exists(path)
		if err != nil || got != want {
			t.Fatalf("Exists(%s) = %v %v, want %v", path, got, err, want)
		}
	}
}
