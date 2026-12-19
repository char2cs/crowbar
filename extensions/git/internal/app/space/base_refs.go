package space

import (
	"cmp"
	"fmt"

	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const headRef = "HEAD"

type BaseRefs struct {
	Calls   *appsession.Session
	Folders ChangeFolders
	Status  *status.Reader
}

func (b BaseRefs) Base(call invocation.Call) (
	ref string,
	err error,
) {
	owner := cmp.Or(call.OwnedFolder, call.FolderKey)
	parent, _, err := b.Folders.OwnedParent(b.Calls.Current().SpaceID, owner)
	if err != nil {
		return "", fmt.Errorf("app: parent of %s: %w", owner, err)
	}
	point, err := b.Status.ForkPoint(call.CWD, parent.Branch)
	if err != nil {
		return "", fmt.Errorf("app: fork point of %s: %w", owner, err)
	}
	return cmp.Or(point.Commit, headRef), nil
}
