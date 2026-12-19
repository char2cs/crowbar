package pendingplan

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type pendingKind struct {
	kind    operation.Kind
	action  string
	consent operation.DeleteConsent
	label   string
}

func spaceDeleteKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "space.delete",
		action:  "space.delete",
		consent: operation.KeepWorkAtRisk,
		label:   "Delete space %s",
	}
}

func repoDeleteKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "git.remove",
		action:  "git.remove-done",
		consent: operation.KeepWorkAtRisk,
		label:   "Delete repository %s",
	}
}

func discardKind() (
	kind pendingKind,
) {
	return pendingKind{
		kind:    "git.discard",
		action:  "git.discard-done",
		consent: operation.DiscardWorkAtRisk,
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
