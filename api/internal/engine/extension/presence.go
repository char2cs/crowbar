package extension

import "github.com/char2cs/crowbar/api/internal/domain"

func (e *Extension) Display(
	id domain.ExtensionID,
) (
	name string,
	enabled bool,
) {
	return e.registry.Display(id)
}
