package registry

import "github.com/char2cs/crowbar/api/internal/domain"

func (r *Registry) Display(
	id domain.ExtensionID,
) (
	name string,
	enabled bool,
) {
	held, _ := r.lookup(id)
	return held.offer.Entry.Name, held.available
}
