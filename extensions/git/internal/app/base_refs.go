package app

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const headRef = "HEAD"

type baseRefs struct {
	calls   *session
	folders changeFolders
	status  *status.Reader
}

func (b baseRefs) Base(call guest.Call) (
	ref string,
	err error,
) {
	owner := cmp.Or(call.OwnedFolder, call.FolderKey)
	parent, found, err := b.folders.OwnedParent(b.calls.Current().SpaceID, owner)
	if err != nil {
		return "", fmt.Errorf("app: parent of %s: %w", owner, err)
	}
	point, err := b.status.ForkPoint(call.CWD, parentBranch(parent, found))
	if err != nil {
		return "", fmt.Errorf("app: fork point of %s: %w", owner, err)
	}
	return cmp.Or(point.Commit, headRef), nil
}

func parentBranch(
	parent change.Folder,
	found bool,
) string {
	if !found {
		return ""
	}
	return parent.Branch
}
