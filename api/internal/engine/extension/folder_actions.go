package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (e *Extension) RenameAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.RenameAction(owner)
}

func (e *Extension) IconAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.IconAction(owner)
}

func (e *Extension) RetryAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.RetryAction(owner)
}

func (e *Extension) HeldAction(
	owner extension.ID,
	action string,
) bool {
	return e.registry.HeldAction(owner, action)
}
