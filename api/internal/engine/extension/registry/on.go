package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) On(
	id extension.ID,
) bool {
	held, declared := r.lookup(id)
	return declared && held.available
}
