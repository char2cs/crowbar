package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Display(
	id extension.ID,
) (
	name string,
	enabled bool,
) {
	held, _ := r.lookup(id)
	return held.offer.Entry.Name, held.available
}
