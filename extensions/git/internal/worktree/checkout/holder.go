package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

const (
	ReasonHeldOutside = "held outside this Space"
	ReasonHeldManaged = "branch is checked out in another Crowbar workspace"
	ReasonHeldAt      = "branch %s is checked out at %s"
)

type Holder struct {
	Kind HolderKind
	Path string
}

func (h Holder) Retryable() bool {
	return h.Kind == Free || h.Kind == HeldByManaged
}

func (h Holder) Detachable(spaceRoot string) bool {
	return !h.Retryable() && owner.Inside(spaceRoot, h.Path)
}
