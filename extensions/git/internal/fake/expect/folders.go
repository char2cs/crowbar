package expect

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
)

func RepoSpec(
	space string,
	key string,
) folder.Spec {
	return folder.Spec{SpaceID: space, Key: key, Style: folder.Style{Label: key}, State: folder.State{Phase: folder.PhaseReady}}
}

func Folders(t Reporter) *folder.Fake {
	t.Helper()
	return folder.NewFolders(fault.NewFaults(), t.TempDir())
}

func Revision(value uint64) *uint64 {
	return &value
}
