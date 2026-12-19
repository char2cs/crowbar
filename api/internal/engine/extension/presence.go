package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (e *Extension) Display(
	id extension.ID,
) (
	name string,
	enabled bool,
) {
	return e.registry.Display(id)
}
