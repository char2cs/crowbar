package extension

import "github.com/char2cs/crowbar/api/internal/domain"

func (e *Extension) RenameAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.RenameAction(owner)
}

func (e *Extension) IconAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.IconAction(owner)
}

func (e *Extension) RetryAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.RetryAction(owner)
}

func (e *Extension) HeldAction(
	owner domain.ExtensionID,
	action string,
) bool {
	return e.registry.HeldAction(owner, action)
}
