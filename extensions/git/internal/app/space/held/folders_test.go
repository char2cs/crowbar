package held_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/space/held"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type countedFolders struct {
	asked int
}

func (c *countedFolders) List(string) (
	folders []spec.Folder,
	err error,
) {
	c.asked++
	return nil, nil
}

func (*countedFolders) AllocatePath(
	string,
	string,
) (
	path string,
	err error,
) {
	return "", nil
}

func list(
	t *testing.T,
	folders interface {
		List(space string) (folders []spec.Folder, err error)
	},
) {
	t.Helper()
	if _, err := folders.List("s1"); err != nil {
		t.Fatalf("list: %v", err)
	}
}

func TestHeldFoldersAreReadOnceUntilReleased(t *testing.T) {
	source := &countedFolders{}
	folders := held.New(source)

	list(t, folders)
	list(t, folders)
	folders.Release()
	list(t, folders)

	if source.asked != 2 {
		t.Fatalf("asked %d times", source.asked)
	}
}
