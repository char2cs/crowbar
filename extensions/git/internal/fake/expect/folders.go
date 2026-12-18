package expect

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
)

func RepoSpec(
	space string,
	key string,
) folder.FolderSpec {
	return folder.FolderSpec{SpaceID: space, Key: key, Style: folder.Style{Label: key}, State: folder.FolderState{Phase: folder.PhaseReady}}
}

func Folders(t *testing.T) *folder.Folders {
	t.Helper()
	return folder.NewFolders(fault.NewFaults(), t.TempDir())
}

func Revision(value uint64) *uint64 {
	return &value
}
