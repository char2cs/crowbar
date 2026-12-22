package ancestry

import (
	"cmp"
	"fmt"

	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const headRef = "HEAD"

type forkBaseRefs struct {
	calls   appsession.Session
	folders ChangeFolders
	status  *status.Reader
}

func NewBaseRefs(
	calls appsession.Session,
	folders ChangeFolders,
	worktreeStatus *status.Reader,
) BaseRefs {
	return forkBaseRefs{calls: calls, folders: folders, status: worktreeStatus}
}

func (b forkBaseRefs) Base(call invocation.Call) (
	ref string,
	err error,
) {
	owner := cmp.Or(call.OwnedFolder, call.FolderKey)
	parent, _, err := b.folders.OwnedParent(b.calls.Current().SpaceID, owner)
	if err != nil {
		return "", fmt.Errorf("app: parent of %s: %w", owner, err)
	}
	point, err := b.status.ForkPoint(call.CWD, parent.Branch)
	if err != nil {
		return "", fmt.Errorf("app: fork point of %s: %w", owner, err)
	}
	return cmp.Or(point.Commit, headRef), nil
}
