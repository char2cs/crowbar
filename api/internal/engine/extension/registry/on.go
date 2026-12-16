package registry

import "github.com/char2cs/crowbar/api/internal/domain"

func (r *Registry) On(
	id domain.ExtensionID,
) bool {
	held, declared := r.lookup(id)
	return declared && held.available
}
