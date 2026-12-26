package ownership

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	noPathReason         = "branch %s has no worktree yet"
	stillHeldReason      = "branch is still held; detach the holder first"
	managedHolderReason  = "branch is checked out in another Crowbar workspace"
	outsideHolderReason  = "held outside this Space"
	parentDirectoryEntry = ".."
)

type States struct {
	CrowbarHome string
	Roots       map[string]string
}

func (s States) Of(
	w legacy.Workspace,
	space string,
) (
	state folder.State,
	detached bool,
) {
	switch {
	case HasOwnPath(w):
		return folder.Ready(), pathMissing(w.CheckoutPath)
	case w.HeldByPath != "":
		return s.held(w, space), false
	default:
		return folder.Failed(fmt.Sprintf(noPathReason, w.RefName)), false
	}
}

func (s States) held(
	w legacy.Workspace,
	space string,
) (
	state folder.State,
) {
	holder := w.HeldByPath
	protected := w.Status == legacy.StatusLocked
	switch {
	case within(s.CrowbarHome, holder):
		return folder.Failed(managedHolderReason)
	case !within(s.Roots[space], holder):
		return folder.Failed(outsideHolderReason)
	case protected:
		return folder.Ready()
	default:
		return folder.Failed(stillHeldReason)
	}
}

func within(
	root string,
	path string,
) (
	inside bool,
) {
	if root == "" {
		return false
	}
	rel, err := filepath.Rel(root, path)
	escapes := rel == parentDirectoryEntry || strings.HasPrefix(rel, parentDirectoryEntry+string(filepath.Separator))
	return err == nil && !escapes
}

func pathMissing(
	path string,
) (
	missing bool,
) {
	_, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}
