package pendingplan

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type pendingKind struct {
	kind    operation.Kind
	action  string
	consent consent.DeleteConsent
	label   string
}

func spaceDeleteKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "space.delete",
		action:  "space.delete",
		consent: consent.KeepWorkAtRisk,
		label:   "Delete space %s",
	}
}

func repoDeleteKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "git.remove",
		action:  "git.remove-done",
		consent: consent.KeepWorkAtRisk,
		label:   "Delete repository %s",
	}
}

func discardKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "git.discard",
		action:  "git.discard-done",
		consent: consent.DiscardWorkAtRisk,
		label:   "Discard worktree %s",
	}
}

func (k pendingKind) labelOf(
	name string,
) (
	label string,
) {
	return fmt.Sprintf(k.label, name)
}
